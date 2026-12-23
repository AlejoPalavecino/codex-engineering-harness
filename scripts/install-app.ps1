#Requires -Version 5.1
<#
.SYNOPSIS
Installs, updates or removes Chuli App for the current Windows user. Preview unless -Apply.
#>
[CmdletBinding()]
param([switch]$Apply, [switch]$Uninstall, [string]$InstallDir, [string]$Version)

$script:AppFiles = @('chuli-app.exe','LICENSE','THIRD_PARTY_LICENSES.txt')
$script:AppRecord = 'app-install.json'

function Get-AppSha256([string]$Path) {
    $sha = [Security.Cryptography.SHA256]::Create()
    try {
        $stream = [IO.File]::OpenRead($Path)
        try { return ([BitConverter]::ToString($sha.ComputeHash($stream))).Replace('-','').ToLowerInvariant() } finally { $stream.Dispose() }
    } finally { $sha.Dispose() }
}

function Resolve-AppLocation([string]$Destination) {
    if ($Destination -notmatch '^[A-Za-z]:[\\/]' -or $Destination -match '[\x00-\x1f]') { throw 'El destino debe ser una carpeta absoluta de un disco local.' }
    $full = [IO.Path]::GetFullPath($Destination).TrimEnd('\','/')
    if ([IO.Path]::GetPathRoot($full).TrimEnd('\') -eq $full) { throw 'El destino no puede ser la raiz de un disco.' }
    for ($cursor = $full; $cursor; $cursor = [IO.Path]::GetDirectoryName($cursor)) {
        if (Test-Path -LiteralPath $cursor) {
            $item = Get-Item -LiteralPath $cursor -Force
            if (-not $item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw 'El destino debe usar carpetas regulares, sin enlaces ni junctions.' }
        }
    }
    return $full
}

function Get-AppShortcutTarget([string]$Path) {
    $shell = New-Object -ComObject WScript.Shell
    try { return $shell.CreateShortcut($Path).TargetPath } finally { [Runtime.InteropServices.Marshal]::ReleaseComObject($shell) | Out-Null }
}

function New-AppShortcut([string]$Path, [string]$Target) {
    $shell = New-Object -ComObject WScript.Shell
    try {
        $link = $shell.CreateShortcut($Path)
        $link.TargetPath = $Target
        $link.WorkingDirectory = Split-Path -Parent $Target
        $link.Description = 'Chuli App'
        $link.Save()
    } finally { [Runtime.InteropServices.Marshal]::ReleaseComObject($shell) | Out-Null }
}

# The installation this script made, or $null when the folder has none. Anything
# it does not recognize stops here, before a file is touched.
function Get-AppInstallation([string]$Destination) {
    $exe = Join-Path $Destination 'chuli-app.exe'
    $record = Join-Path $Destination $script:AppRecord
    foreach ($name in ($script:AppFiles + $script:AppRecord)) {
        $path = Join-Path $Destination $name
        if (Test-Path -LiteralPath $path) {
            $item = Get-Item -LiteralPath $path -Force
            if ($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw "No es un archivo regular: $path" }
        }
    }
    if (-not (Test-Path -LiteralPath $record)) {
        foreach ($name in $script:AppFiles) {
            if (Test-Path -LiteralPath (Join-Path $Destination $name)) { throw "La carpeta ya tiene $name y no lo puso este instalador; no se modifico." }
        }
        return $null
    }
    $data = [IO.File]::ReadAllText($record) | ConvertFrom-Json
    if ($data.schema -ne 1 -or $data.version -notmatch '^\d+\.\d+\.\d+$') { throw 'El registro de la instalacion no es valido; revisalo.' }
    foreach ($name in $script:AppFiles) {
        $path = Join-Path $Destination $name
        if (-not (Test-Path -LiteralPath $path) -or (Get-AppSha256 $path) -ne $data.files.$name) { throw "$name fue modificado o falta; revisalo antes de seguir." }
    }
    try { [IO.File]::Open($exe,[IO.FileMode]::Open,[IO.FileAccess]::ReadWrite,[IO.FileShare]::None).Dispose() }
    catch { throw 'Chuli App esta abierta o su archivo esta en uso. Cerrala y volve a intentar.' }
    return $data
}

function Assert-AppShortcut([string]$Shortcut, [string]$Destination) {
    if ((Test-Path -LiteralPath $Shortcut) -and (Get-AppShortcutTarget $Shortcut) -ne (Join-Path $Destination 'chuli-app.exe')) {
        throw 'Ya existe un acceso directo Chuli App que apunta a otro lugar; no se modifico.'
    }
}

function Install-ChuliAppPackage {
    [CmdletBinding()]
    param([string]$Archive, [string]$Sha256, [string]$ReleaseVersion, [string]$Destination, [string]$Shortcut, [switch]$Apply)
    $ErrorActionPreference = 'Stop'
    if ($ReleaseVersion -notmatch '^\d+\.\d+\.\d+$' -or $Sha256 -notmatch '^[a-fA-F0-9]{64}$') { throw 'Version o SHA-256 invalido.' }
    $Destination = Resolve-AppLocation $Destination
    $previous = Get-AppInstallation $Destination
    if ($previous -and [version]$ReleaseVersion -lt [version]$previous.version) { throw 'Este instalador no baja de version. Desinstala y volve a instalar la que necesites.' }
    Assert-AppShortcut $Shortcut $Destination
    $hadShortcut = Test-Path -LiteralPath $Shortcut
    if ($previous) { Write-Output "Chuli App: $($previous.version) -> $ReleaseVersion en $Destination" } else { Write-Output "Chuli App $ReleaseVersion -> $Destination" }
    Write-Output "Acceso directo: $Shortcut"
    if (-not $Apply) { Write-Output 'Vista previa. Agrega -Apply para confirmar.'; return }

    Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem
    $token = [guid]::NewGuid().ToString('N')
    $new = Join-Path $Destination ".chuli-app-new-$token"
    $old = Join-Path $Destination ".chuli-app-old-$token"
    $all = $script:AppFiles + $script:AppRecord
    $saved = @(); $placed = @(); $restored = $true
    try {
        New-Item -ItemType Directory -Path $new,$old -Force | Out-Null
        # Verified and extracted through one handle, so the file cannot change in between.
        $stream = [IO.File]::Open($Archive,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
        try {
            if ((Get-AppSha256 $Archive) -ne $Sha256.ToLowerInvariant()) { throw 'SHA-256 incorrecto; no se modifico la instalacion.' }
            $zip = New-Object IO.Compression.ZipArchive($stream,[IO.Compression.ZipArchiveMode]::Read)
            try {
                if ((@($zip.Entries | ForEach-Object { $_.FullName }) -join '|') -cne ($script:AppFiles -join '|')) { throw 'El ZIP no contiene exactamente los archivos esperados.' }
                foreach ($entry in $zip.Entries) {
                    if ($entry.Length -lt 2 -or $entry.Length -gt 256MB) { throw "Tamano inesperado: $($entry.FullName)" }
                    [IO.Compression.ZipFileExtensions]::ExtractToFile($entry,(Join-Path $new $entry.FullName),$false)
                }
            } finally { $zip.Dispose() }
        } finally { $stream.Dispose() }
        $header = [IO.File]::OpenRead((Join-Path $new 'chuli-app.exe'))
        try { if ($header.ReadByte() -ne 77 -or $header.ReadByte() -ne 90) { throw 'El paquete no contiene un ejecutable Windows.' } } finally { $header.Dispose() }
        $hashes = [ordered]@{}
        foreach ($name in $script:AppFiles) { $hashes[$name] = Get-AppSha256 (Join-Path $new $name) }
        $json = [ordered]@{schema=1;version=$ReleaseVersion;files=$hashes} | ConvertTo-Json
        [IO.File]::WriteAllText((Join-Path $new $script:AppRecord),$json,(New-Object Text.UTF8Encoding($false)))

        foreach ($name in $all) {
            $target = Join-Path $Destination $name
            if (Test-Path -LiteralPath $target) { [IO.File]::Move($target,(Join-Path $old $name)); $saved += $name }
            [IO.File]::Move((Join-Path $new $name),$target); $placed += $name
        }
        if (-not $hadShortcut) {
            New-Item -ItemType Directory -Path (Split-Path -Parent $Shortcut) -Force | Out-Null
            New-AppShortcut $Shortcut (Join-Path $Destination 'chuli-app.exe')
        }
        Write-Output 'Listo. Abri Chuli App desde el menu Inicio.'
    } catch {
        $failure = $_
        try {
            foreach ($name in $placed) { [IO.File]::Delete((Join-Path $Destination $name)) }
            foreach ($name in $saved) { [IO.File]::Move((Join-Path $old $name),(Join-Path $Destination $name)) }
            if (-not $hadShortcut -and (Test-Path -LiteralPath $Shortcut)) { [IO.File]::Delete($Shortcut) }
        } catch { $restored = $false; Write-Warning "No se pudo restaurar todo ($($_.Exception.Message)). La version anterior quedo en $old" }
        throw $failure
    } finally {
        $folders = @($new); if ($restored) { $folders += $old }
        foreach ($folder in $folders) {
            if (Test-Path -LiteralPath $folder) {
                foreach ($name in $all) { [IO.File]::Delete((Join-Path $folder $name)) }
                [IO.Directory]::Delete($folder)
            }
        }
        if (-not $previous -and (Test-Path -LiteralPath $Destination) -and -not (Get-ChildItem -LiteralPath $Destination -Force)) { [IO.Directory]::Delete($Destination) }
    }
}

function Uninstall-ChuliApp {
    [CmdletBinding()]
    param([string]$Destination, [string]$Shortcut, [switch]$Apply)
    $ErrorActionPreference = 'Stop'
    $Destination = Resolve-AppLocation $Destination
    $previous = Get-AppInstallation $Destination
    if (-not $previous) { throw "No hay una instalacion de Chuli App en $Destination." }
    $ownShortcut = (Test-Path -LiteralPath $Shortcut) -and (Get-AppShortcutTarget $Shortcut) -eq (Join-Path $Destination 'chuli-app.exe')
    Write-Output "Quitar Chuli App $($previous.version) de $Destination. Tus proyectos, sesiones y worktrees se conservan."
    if (-not $Apply) { Write-Output 'Vista previa. Agrega -Apply para confirmar.'; return }
    if ($ownShortcut) { [IO.File]::Delete($Shortcut) }
    # The record goes last: if this stops halfway, the folder still says what it is.
    foreach ($name in ($script:AppFiles + $script:AppRecord)) { [IO.File]::Delete((Join-Path $Destination $name)) }
    if (-not (Get-ChildItem -LiteralPath $Destination -Force)) { [IO.Directory]::Delete($Destination) }
    Write-Output 'Chuli App desinstalada.'
}

function Install-ChuliApp([switch]$Apply, [switch]$Uninstall, [string]$InstallDir, [string]$Version) {
    $ErrorActionPreference = 'Stop'
    if ($env:OS -ne 'Windows_NT' -or -not [Environment]::Is64BitOperatingSystem -or $env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { throw 'Este instalador requiere Windows x64.' }
    if (-not $InstallDir) { $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\ChuliApp' }
    $shortcut = Join-Path ([Environment]::GetFolderPath('Programs')) 'Chuli App.lnk'
    if ($Uninstall) { Uninstall-ChuliApp -Destination $InstallDir -Shortcut $shortcut -Apply:$Apply; return }
    if ($Version -and $Version -notmatch '^\d+\.\d+\.\d+$') { throw 'Usa una version estable como 3.1.0.' }
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $repo = 'AlejoPalavecino/codex-engineering-harness'
    $tag = 'latest'; if ($Version) { $tag = "tags/v$Version" }
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/$tag" -Headers @{'User-Agent'='Chuli-App-Installer'}
    if ($release.draft -or $release.prerelease -or $release.tag_name -notmatch '^v(\d+\.\d+\.\d+)$') { throw 'No se encontro una release estable valida.' }
    $Version = $Matches[1]
    $name = "chuli-app_v${Version}_windows_amd64.zip"
    $base = "https://github.com/$repo/releases/download/v$Version/"
    $download = Join-Path ([IO.Path]::GetTempPath()) ('chuli-app-download-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $download | Out-Null
    $archive = Join-Path $download $name; $sumsFile = Join-Path $download 'SHA256SUMS.txt'
    try {
        Invoke-WebRequest -UseBasicParsing -Uri ($base + 'SHA256SUMS.txt') -OutFile $sumsFile
        $sums = @([IO.File]::ReadAllLines($sumsFile) | Where-Object { $_ -match ('^[a-fA-F0-9]{64}\s+' + [regex]::Escape($name) + '\s*$') })
        if ($sums.Count -ne 1) { throw 'La release no publica un checksum unico para Chuli App.' }
        if ($Apply) { $ProgressPreference = 'SilentlyContinue'; Invoke-WebRequest -UseBasicParsing -Uri ($base + $name) -OutFile $archive }
        Install-ChuliAppPackage -Archive $archive -Sha256 $sums[0].Substring(0,64) -ReleaseVersion $Version -Destination $InstallDir -Shortcut $shortcut -Apply:$Apply
    } finally {
        foreach ($file in @($archive,$sumsFile)) { [IO.File]::Delete($file) }
        [IO.Directory]::Delete($download)
    }
}

if ($MyInvocation.InvocationName -ne '.') { Install-ChuliApp -Apply:$Apply -Uninstall:$Uninstall -InstallDir $InstallDir -Version $Version }
