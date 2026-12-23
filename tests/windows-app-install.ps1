# Installs, updates, restores and removes Chuli App in a disposable folder.
$ErrorActionPreference = 'Stop'
$source = Join-Path $PSScriptRoot '../scripts/install-app.ps1'
. $source
Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem

$root = Join-Path ([IO.Path]::GetTempPath()) ('chuli-app-test-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $root | Out-Null
$dest = Join-Path $root 'Programs\ChuliApp'
$shortcut = Join-Path $root 'Menu\Chuli App.lnk'
$exe = Join-Path $dest 'chuli-app.exe'

function Assert([bool]$Ok, [string]$What) { if (-not $Ok) { throw "FALLO: $What" } }
function Assert-Fails([scriptblock]$Action, [string]$Like) {
    try { & $Action | Out-Null } catch { Assert ($_.Exception.Message -like $Like) "se esperaba '$Like' y fallo con '$($_.Exception.Message)'"; return }
    throw "FALLO: se esperaba un rechazo como '$Like'"
}
function New-Package([string]$Name, [string]$Payload, [string[]]$Extra = @()) {
    $dir = Join-Path $root "src-$Name"; New-Item -ItemType Directory -Path $dir | Out-Null
    $archive = Join-Path $root "$Name.zip"
    $zip = [IO.Compression.ZipFile]::Open($archive,[IO.Compression.ZipArchiveMode]::Create)
    try {
        foreach ($file in (@('chuli-app.exe','LICENSE','THIRD_PARTY_LICENSES.txt') + $Extra)) {
            $path = Join-Path $dir $file
            $text = "texto $Name"; if ($file -eq 'chuli-app.exe') { $text = $Payload }
            [IO.File]::WriteAllText($path,$text)
            [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip,$path,$file) | Out-Null
        }
    } finally { $zip.Dispose() }
    return @{Archive=$archive;Sha256=(Get-AppSha256 $archive);Destination=$dest;Shortcut=$shortcut}
}
function Get-Snapshot { (Get-ChildItem -LiteralPath $dest -Force -Recurse | Sort-Object FullName | ForEach-Object { $h=''; if (-not $_.PSIsContainer) { $h=Get-AppSha256 $_.FullName }; "$($_.Name)=$h" }) -join ';' }

try {
    $one = New-Package 'one' 'MZ-uno'; $two = New-Package 'two' 'MZ-dos'

    Install-ChuliAppPackage @one -ReleaseVersion 3.1.0 | Out-Null
    Assert (-not (Test-Path -LiteralPath $dest)) 'la vista previa no crea archivos'

    $bad = $one.Clone(); $bad.Sha256 = '0' * 64
    Assert-Fails { Install-ChuliAppPackage @bad -ReleaseVersion 3.1.0 -Apply } 'SHA-256 incorrecto*'
    Assert (-not (Test-Path -LiteralPath $dest)) 'un paquete rechazado no deja carpetas'

    Install-ChuliAppPackage @one -ReleaseVersion 3.1.0 -Apply | Out-Null
    Assert ([IO.File]::ReadAllText($exe) -eq 'MZ-uno') 'instala el ejecutable'
    Assert ((Get-AppShortcutTarget $shortcut) -eq $exe) 'crea el acceso directo'
    Assert (@(Get-ChildItem -LiteralPath $dest -Force).Count -eq 4) 'no deja temporales'

    Install-ChuliAppPackage @two -ReleaseVersion 3.2.0 -Apply | Out-Null
    Assert ([IO.File]::ReadAllText($exe) -eq 'MZ-dos') 'actualiza'
    Assert-Fails { Install-ChuliAppPackage @one -ReleaseVersion 3.1.0 -Apply } 'Este instalador no baja de version*'

    $before = Get-Snapshot
    foreach ($case in @(@((New-Package 'extra' 'MZ-x' @('otro.txt')),'El ZIP no contiene*'),@((New-Package 'noexe' 'hola'),'El paquete no contiene un ejecutable*'))) {
        $package = $case[0]
        Assert-Fails { Install-ChuliAppPackage @package -ReleaseVersion 3.3.0 -Apply } $case[1]
        Assert ((Get-Snapshot) -eq $before) "un paquete invalido no cambia nada ($($case[1]))"
    }

    # A failure after the files were replaced restores the previous version.
    [IO.File]::Delete($shortcut)
    function New-AppShortcut { throw 'fallo simulado' }
    Assert-Fails { Install-ChuliAppPackage @one -ReleaseVersion 3.3.0 -Apply } 'fallo simulado'
    Assert ((Get-Snapshot) -eq $before) 'restaura la version anterior'
    . $source
    Install-ChuliAppPackage @two -ReleaseVersion 3.2.0 -Apply | Out-Null
    Assert (Test-Path -LiteralPath $shortcut) 'repetir la instalacion repone el acceso directo'

    $busy = [IO.File]::Open($exe,[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
    try { Assert-Fails { Install-ChuliAppPackage @one -ReleaseVersion 3.3.0 -Apply } 'Chuli App esta abierta*' } finally { $busy.Dispose() }

    $before = Get-Snapshot
    Uninstall-ChuliApp -Destination $dest -Shortcut $shortcut | Out-Null
    Assert ((Get-Snapshot) -eq $before) 'la vista previa de quitar no borra'

    [IO.File]::WriteAllText($exe,'MZ-ajeno')
    Assert-Fails { Install-ChuliAppPackage @one -ReleaseVersion 3.3.0 -Apply } 'chuli-app.exe fue modificado*'
    Assert-Fails { Uninstall-ChuliApp -Destination $dest -Shortcut $shortcut -Apply } 'chuli-app.exe fue modificado*'
    [IO.File]::WriteAllText($exe,'MZ-dos')

    $mine = Join-Path $dest 'notas.txt'; [IO.File]::WriteAllText($mine,'mio')
    Uninstall-ChuliApp -Destination $dest -Shortcut $shortcut -Apply | Out-Null
    Assert (@(Get-ChildItem -LiteralPath $dest -Force).Count -eq 1 -and (Test-Path -LiteralPath $mine)) 'quitar conserva los archivos ajenos'
    Assert (-not (Test-Path -LiteralPath $shortcut)) 'quitar borra el acceso directo propio'
    [IO.File]::Delete($mine)

    [IO.File]::WriteAllText($exe,'MZ-manual')
    Assert-Fails { Install-ChuliAppPackage @one -ReleaseVersion 3.1.0 -Apply } '*no lo puso este instalador*'
    [IO.File]::Delete($exe)
    New-AppShortcut $shortcut (Join-Path $env:WINDIR 'notepad.exe')
    Assert-Fails { Install-ChuliAppPackage @one -ReleaseVersion 3.1.0 -Apply } 'Ya existe un acceso directo*'
    foreach ($place in @('C:\','relativa','\\servidor\carpeta')) { Assert-Fails { Resolve-AppLocation $place } 'El destino*' }
    Write-Output 'OK: vista previa, instalacion, actualizacion, restauracion, desinstalacion y rechazos.'
} finally {
    Remove-Item -LiteralPath $root -Recurse -Force
}
