#Requires -Version 5.1
# Integration contract: real installer/rollback, synthetic homes only; no network.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$repo = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$tempParent = [IO.Path]::GetFullPath([IO.Path]::GetTempPath())
$sandbox = Join-Path $tempParent ('codex-ttp-resources-' + [guid]::NewGuid().ToString('N'))
$engine = (Get-Process -Id $PID).Path
$resources = @(
    @{source='templates/feature-tasks.md'; target='harness/templates/feature-tasks.md'},
    @{source='docs/protocols/TTP.md'; target='harness/docs/protocols/TTP.md'},
    @{source='scripts/taskboard.py'; target='harness/bin/taskboard.py'},
    @{source='scripts/workflow_friction.py'; target='harness/bin/workflow_friction.py'},
    @{source='docs/evaluations/workflow-friction.md'; target='harness/docs/evaluations/workflow-friction.md'},
    @{source='tests/fixtures/workflow-friction/baseline.json'; target='harness/evaluations/workflow-friction/baseline.json'},
    @{source='tests/fixtures/workflow-friction/candidate.json'; target='harness/evaluations/workflow-friction/candidate.json'},
    @{source='docs/protocols/OPERATIONS.md'; target='harness/docs/protocols/OPERATIONS.md'}
)
$failures = New-Object 'System.Collections.Generic.List[string]'

function Assert-That([bool]$condition, [string]$message) {
    if (-not $condition) { throw $message }
}
function Write-Fixture([string]$path, [string]$text) {
    New-Item -ItemType Directory -Path (Split-Path -Parent $path) -Force | Out-Null
    [IO.File]::WriteAllText($path, $text, (New-Object Text.UTF8Encoding($false)))
}
. (Join-Path $repo 'scripts/profile.ps1')
function Hash([string]$path) {
    Assert-That (Test-Path -LiteralPath $path -PathType Leaf) ('Falta recurso: ' + $path)
    return Get-ChuliFileSha256 $path
}
function Snapshot([string]$directory) {
    if (-not (Test-Path -LiteralPath $directory)) { return '<absent>' }
    $base = [IO.Path]::GetFullPath($directory).TrimEnd('\','/')
    $entries = @(Get-ChildItem -LiteralPath $directory -Force -Recurse | Sort-Object FullName | ForEach-Object {
        $relative = $_.FullName.Substring($base.Length)
        if ($_.PSIsContainer) { 'D ' + $relative } else { 'F ' + $relative + ' ' + (Hash $_.FullName) }
    })
    return ($entries -join "`n")
}
function Run-Script([string]$name, [string]$homePath, [string[]]$options = @(), [bool]$expectSuccess = $true) {
    $previousPreference = $ErrorActionPreference
    try {
        # Windows PowerShell 5.1 wraps redirected native stderr as ErrorRecord.
        # Capture it before checking the child exit code, including expected failures.
        $ErrorActionPreference = 'Continue'
        $output = & $engine -NoProfile -File (Join-Path $repo ('scripts/' + $name + '.ps1')) -CodexHome $homePath @options 2>&1
        $exitCode = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $previousPreference
    }
    if ($expectSuccess) {
        Assert-That ($exitCode -eq 0) ($name + ' falló: ' + ($output -join "`n"))
    } else {
        Assert-That ($exitCode -ne 0) ($name + ' debía rechazar la operación')
    }
    return ($output -join "`n")
}
function Read-State([string]$homePath) {
    return (Get-Content -LiteralPath (Join-Path $homePath 'harness-install/state.json') -Raw | ConvertFrom-Json)
}
function Assert-Installed([string]$homePath) {
    $state = Read-State $homePath
    foreach ($resource in $resources) {
        $actual = Hash (Join-Path $homePath $resource.target)
        Assert-That ($actual -eq (Hash (Join-Path $repo $resource.source))) ('Copia no exacta: ' + $resource.target)
        $managedHash = $null
        if ($null -ne $state.managed_files) {
            foreach ($entry in $state.managed_files.PSObject.Properties) {
                if ($entry.Name -eq $resource.target) { $managedHash = [string]$entry.Value }
            }
        }
        Assert-That ($managedHash -eq $actual) ('Hash no registrado en managed_files: ' + $resource.target)
    }
}
function Case([string]$name, [scriptblock]$body) {
    $homePath = Join-Path $sandbox $name
    try {
        & $body $homePath
        Write-Output ('PASS: ' + $name)
    } catch {
        $failures.Add(($name + ': ' + $_.Exception.Message))
        Write-Output ('FAIL: ' + $name + ': ' + $_.Exception.Message)
    }
}

try {
    New-Item -ItemType Directory -Path $sandbox | Out-Null
    Case 'dry-run' {
        param($homePath)
        $before = Snapshot $homePath
        $plan = Run-Script 'install' $homePath
        Assert-That ((Snapshot $homePath) -eq $before) 'Dry-run creó archivos o carpetas en home ausente.'
        foreach ($resource in $resources) {
            Assert-That ($plan.Contains($resource.target)) ('Dry-run omitió recurso del plan: ' + $resource.target)
        }
        Write-Fixture (Join-Path $homePath 'foreign.txt') 'archivo ajeno'
        Write-Fixture (Join-Path $homePath $resources[0].target) 'plantilla personal'
        $before = Snapshot $homePath
        $null = Run-Script 'install' $homePath
        Assert-That ((Snapshot $homePath) -eq $before) 'Dry-run modificó el home existente.'
    }
    Case 'fresh-install-and-rollback' {
        param($homePath)
        $foreign = Join-Path $homePath 'harness/templates/foreign.md'
        Write-Fixture $foreign 'documento ajeno'
        $foreignHash = Hash $foreign
        $null = Run-Script 'install' $homePath @('-Apply')
        Assert-Installed $homePath
        $state = Read-State $homePath
        foreach ($resource in $resources) {
            $record = @($state.files | Where-Object { $_.path -eq $resource.target })[0]
            Assert-That (-not $record.existed) ('Recurso nuevo marcado como previo: ' + $resource.target)
        }
        $null = Run-Script 'verify' $homePath
        $project = Join-Path $sandbox 'synthetic-project/odd/tasks/feature.md'
        $template = [IO.File]::ReadAllText((Join-Path $homePath 'harness/templates/feature-tasks.md'))
        Write-Fixture $project ($template.Replace('- **Approval:** pending', '- **Approval:** approved'))
        $output = & python (Join-Path $homePath 'harness/bin/taskboard.py') check $project 2>&1
        Assert-That ($LASTEXITCODE -eq 0) ('Plantilla instalada rechazada por validador instalado: ' + ($output -join "`n"))
        $baseline = Join-Path $homePath 'harness/evaluations/workflow-friction/baseline.json'
        $candidate = Join-Path $homePath 'harness/evaluations/workflow-friction/candidate.json'
        $comparison = & python (Join-Path $homePath 'harness/bin/workflow_friction.py') $baseline $candidate
        Assert-That ($LASTEXITCODE -eq 0) 'El comparador instalado rechazó el piloto sintético.'
        $result = ($comparison -join "`n") | ConvertFrom-Json
        $scenario = $result.scenarios | Where-Object { $_.scenario -eq 'r2-interruption' }
        $duration = $scenario.metrics.first_useful_test_seconds
        Assert-That ($result.synthetic -and $duration.status -eq 'UNKNOWN' -and $null -eq $duration.delta) 'El piloto instalado asignó un delta a un tiempo desconocido.'


        $qualityFixture = Join-Path $repo 'tests/fixtures/taskboard-quality.md'
        $output = & python -X utf8 (Join-Path $homePath 'harness/bin/taskboard.py') quality $qualityFixture TASK-001 2>&1
        Assert-That ($LASTEXITCODE -eq 1 -and ($output -join "`n") -match 'not-run') 'El validador instalado no reporta verificaciones sin ejecutar.'
        $before = Snapshot $homePath
        $null = Run-Script 'rollback' $homePath
        Assert-That ((Snapshot $homePath) -eq $before) 'Dry-run rollback modificó el home.'
        $null = Run-Script 'rollback' $homePath @('-Apply')
        foreach ($resource in $resources) {
            Assert-That (-not (Test-Path -LiteralPath (Join-Path $homePath $resource.target))) ('Rollback no retiró ' + $resource.target)
        }
        Assert-That ((Hash $foreign) -eq $foreignHash) 'Rollback modificó archivo ajeno.'
        Assert-That (-not (Test-Path -LiteralPath (Join-Path $homePath 'harness-install/state.json'))) 'Rollback dejó manifiesto nuevo activo.'
    }
    Case 'repeat-install' {
        param($homePath)
        $null = Run-Script 'install' $homePath @('-Apply')
        Assert-Installed $homePath
        $firstStateHash = Hash (Join-Path $homePath 'harness-install/state.json')
        $null = Run-Script 'install' $homePath @('-Apply')
        Assert-Installed $homePath
        $stateAfterRepeat = Read-State $homePath
        Assert-That (@($stateAfterRepeat.files).Count -eq 0) 'La reinstalación sin cambios debía tener cero operaciones de backup.'
        $managedCount = 0
        foreach ($entry in $stateAfterRepeat.managed_files.PSObject.Properties) { $managedCount++ }
        $expectedCount = 8 + @(Get-ChildItem (Join-Path $repo 'skills') -File -Recurse -Force).Count +
            @(Get-ChildItem (Join-Path $repo 'agents/*.toml') -File).Count +
            @(Get-ChildItem (Join-Path $repo 'docs/protocols') -File -Recurse).Count
        Assert-That ($managedCount -eq $expectedCount) ('La reinstalación perdió el inventario de archivos administrados; encontrados: ' + $managedCount)
        foreach ($resource in $resources) {
            Assert-That ((Hash (Join-Path $homePath $resource.target)) -eq (Hash (Join-Path $repo $resource.source))) ('Reinstalación cambió ' + $resource.target)
        }
        $null = Run-Script 'verify' $homePath
        $null = Run-Script 'rollback' $homePath @('-Apply')
        Assert-That ((Hash (Join-Path $homePath 'harness-install/state.json')) -eq $firstStateHash) 'Rollback de reinstalación no restauró manifiesto anterior.'
        Assert-Installed $homePath
        $null = Run-Script 'rollback' $homePath @('-Apply')
        foreach ($resource in $resources) {
            Assert-That (-not (Test-Path -LiteralPath (Join-Path $homePath $resource.target))) ('Segundo rollback no retiró ' + $resource.target)
        }
    }
    Case 'legacy-empty-inventory-upgrade' {
        param($homePath)
        $resource = @{source='skills/harness-specification/SKILL.md'; target='skills/harness-specification/SKILL.md'}
        $target = Join-Path $homePath $resource.target
        $fixture = Join-Path $repo 'tests/fixtures/legacy-v0.2.0-harness-specification.md'
        $legacyText = [IO.File]::ReadAllText($fixture).Replace("`r`n", "`n")
        Write-Fixture $target $legacyText
        $legacyHash = Hash $target
        $baselines = Get-Content -LiteralPath (Join-Path $repo 'scripts/legacy-managed-hashes.json') -Raw | ConvertFrom-Json
        Assert-That ($legacyHash -eq $baselines.'0.2.0'.'skills/harness-specification/SKILL.md') 'Fixture legacy no coincide con la huella oficial v0.2.0.'
        Write-Fixture (Join-Path $homePath 'harness-install/state.json') '{"version":"0.2.0","files":[],"previous_state_existed":false}'
        $null = Run-Script 'install' $homePath @('-Apply')
        $sourceHash = Hash (Join-Path $repo $resource.source)
        Assert-That ((Hash $target) -eq $sourceHash) 'El archivo oficial v0.2.0 fue preservado como si fuera una personalización.'
        $state = Read-State $homePath
        Assert-That ($state.managed_files.'skills/harness-specification/SKILL.md' -eq $sourceHash) 'No se recuperó el baseline administrado durante la migración.'
        Assert-That (-not ($state.preserved_customizations -contains $resource.target)) 'El archivo oficial se clasificó como personalización.'
        $null = Run-Script 'verify' $homePath
    }
    Case 'verify-rejects-missing-required-resource' {
        param($homePath)
        $null = Run-Script 'install' $homePath @('-Apply')
        $target = Join-Path $homePath 'harness/bin/taskboard.py'
        Remove-Item -LiteralPath $target -Force
        $before = Snapshot $homePath
        $null = Run-Script 'verify' $homePath @() $false
        Assert-That ((Snapshot $homePath) -eq $before) 'La verificación modificó el home al detectar un recurso faltante.'
    }
    Case 'rollback-preflight-rejects-missing-backup' {
        param($homePath)
        foreach ($resource in $resources[0..1]) {
            Write-Fixture (Join-Path $homePath $resource.target) ('original: ' + $resource.target)
        }
        $null = Run-Script 'install' $homePath @('-Apply', '-ReplaceCustomized')
        $state = Read-State $homePath
        $record = @($state.files | Where-Object { $_.path -eq $resources[1].target })[0]
        Assert-That ([bool]$record.existed) 'El caso no generó un backup de un archivo previo.'
        $missingBackup = Join-Path $state.backup_dir $resources[1].target
        Remove-Item -LiteralPath $missingBackup -Force
        $before = Snapshot $homePath
        $null = Run-Script 'rollback' $homePath @('-Apply') $false
        Assert-That ((Snapshot $homePath) -eq $before) 'Rollback modificó archivos antes de detectar el backup faltante.'
    }
    Case 'rollback-preflight-rejects-corrupt-previous-manifest' {
        param($homePath)
        $null = Run-Script 'install' $homePath @('-Apply')
        $null = Run-Script 'install' $homePath @('-Apply')
        $state = Read-State $homePath
        Assert-That ([bool]$state.previous_state_existed) 'El caso no generó un manifiesto anterior.'
        $previous = Join-Path $state.backup_dir '_previous_state.json'
        Write-Fixture $previous '{invalid json'
        $before = Snapshot $homePath
        $null = Run-Script 'rollback' $homePath @('-Apply') $false
        Assert-That ((Snapshot $homePath) -eq $before) 'Rollback modificó archivos con un manifiesto anterior corrupto.'
    }
    Case 'preserve-customized' {
        param($homePath)
        foreach ($resource in $resources[0..1]) {
            Write-Fixture (Join-Path $homePath $resource.target) ('personalización: ' + $resource.target)
        }
        $before = @($resources[0..1] | ForEach-Object { Hash (Join-Path $homePath $_.target) })
        $null = Run-Script 'install' $homePath @('-Apply')
        $state = Read-State $homePath
        for ($index = 0; $index -lt 2; $index++) {
            $resource = $resources[$index]
            Assert-That ((Hash (Join-Path $homePath $resource.target)) -eq $before[$index]) ('Personalización sobrescrita: ' + $resource.target)
            Assert-That ($state.preserved_customizations -contains $resource.target) ('Personalización no informada: ' + $resource.target)
        }
        $null = Run-Script 'rollback' $homePath @('-Apply')
        for ($index = 0; $index -lt 2; $index++) {
            Assert-That ((Hash (Join-Path $homePath $resources[$index].target)) -eq $before[$index]) 'Rollback perdió personalización conservada.'
        }
    }
    Case 'replace-customized-and-restore' {
        param($homePath)
        foreach ($resource in $resources[0..1]) {
            Write-Fixture (Join-Path $homePath $resource.target) ('original personalizado: ' + $resource.target)
        }
        $before = @($resources[0..1] | ForEach-Object { Hash (Join-Path $homePath $_.target) })
        $null = Run-Script 'install' $homePath @('-Apply', '-ReplaceCustomized')
        Assert-Installed $homePath
        $state = Read-State $homePath
        for ($index = 0; $index -lt 2; $index++) {
            $resource = $resources[$index]
            $record = @($state.files | Where-Object { $_.path -eq $resource.target })[0]
            Assert-That ([bool]$record.existed) 'Falta registro del original personalizado.'
            Assert-That ($record.backup_sha256 -eq $before[$index]) 'Manifiesto no registró hash del original.'
            Assert-That ((Hash (Join-Path $state.backup_dir $resource.target)) -eq $before[$index]) 'Backup no conserva original exacto.'
        }
        $null = Run-Script 'rollback' $homePath @('-Apply')
        for ($index = 0; $index -lt 2; $index++) {
            Assert-That ((Hash (Join-Path $homePath $resources[$index].target)) -eq $before[$index]) 'Rollback no restauró original personalizado.'
        }
    }
    Case 'reject-modified-resource-without-partial-rollback' {
        param($homePath)
        foreach ($resource in $resources[0..1]) {
            $isolatedHome = Join-Path $homePath ([IO.Path]::GetFileName($resource.target))
            $null = Run-Script 'install' $isolatedHome @('-Apply')
            Assert-Installed $isolatedHome
            [IO.File]::AppendAllText((Join-Path $isolatedHome $resource.target), "`nCambio después de instalar")
            $before = Snapshot $isolatedHome
            $null = Run-Script 'rollback' $isolatedHome @('-Apply') $false
            Assert-That ((Snapshot $isolatedHome) -eq $before) ('Rollback parcial al detectar deriva en ' + $resource.target)
        }
    }
    Case 'preserve-personal-instructions-added-after-install' {
        param($homePath)
        $instructions = Join-Path $homePath 'AGENTS.md'
        Write-Fixture $instructions "antes`r`n"
        $null = Run-Script 'install' $homePath @('-Apply')
        [IO.File]::AppendAllText($instructions, 'después')
        $null = Run-Script 'verify' $homePath
        $null = Run-Script 'rollback' $homePath @('-Apply')
        Assert-That ([IO.File]::ReadAllText($instructions) -eq "antes`r`ndespués") 'Rollback perdió texto personal fuera del bloque Chuli.'
    }
    Case 'gentle-routing-refused' {
        param($homePath)
        Write-Fixture (Join-Path $homePath 'AGENTS.md') "<!-- gentle-ai:agent-routing -->`nroute`n<!-- /gentle-ai:agent-routing -->"
        $before = Snapshot $homePath
        $message = Run-Script 'install' $homePath @('-Apply','-ReplaceCustomized') $false
        Assert-That ($message.Contains('CHULI_GENTLE_CONFLICT') -and $message.Contains('AGENTS.md')) 'Conflicto sin origen identificable.'
        Assert-That ((Snapshot $homePath) -eq $before) 'La instalación escribió sobre un orquestador ajeno.'
    }
    Case 'explicit-gentle-adoption-and-rollback' {
        param($homePath)
        $target = Join-Path $homePath 'AGENTS.md'
        $source = "my rules`r`n<!-- gentle-ai:persona -->`r`nmy persona`r`n<!-- /gentle-ai:persona -->`r`n" +
            "<!-- gentle-ai:sdd-orchestrator -->`r`nlegacy rules`r`n<!-- /gentle-ai:sdd-orchestrator -->`r`n" +
            "personal middle`r`n<!-- gentle-ai:agent-routing -->`r`n" +
            "<!-- gentle-ai:remote-authorization -->`r`nowned child`r`n<!-- /gentle-ai:remote-authorization -->`r`n" +
            "<!-- /gentle-ai:agent-routing -->`r`n<!-- gentle-ai:engram-protocol -->`r`nMCP`r`n<!-- /gentle-ai:engram-protocol -->`r`n"
        Write-Fixture $target $source
        $original = Hash $target
        $before = Snapshot $homePath
        $plan = Run-Script 'install' $homePath @('-AdoptGentleRouting')
        Assert-That ($plan.Contains('sdd-orchestrator, agent-routing') -and (Snapshot $homePath) -eq $before) 'La vista previa no fue segura o no detalló las secciones.'
        $null = Run-Script 'install' $homePath @('-AdoptGentleRouting','-Apply')
        $null = Run-Script 'verify' $homePath
        $state = Read-State $homePath
        Assert-That ((Hash (Join-Path $state.backup_dir 'AGENTS.md')) -eq $original) 'No se respaldó el original exacto.'
        $installed = [IO.File]::ReadAllText($target)
        foreach ($text in @('personal middle','gentle-ai:persona','gentle-ai:engram-protocol','chuli:orchestrator')) {
            Assert-That ($installed.Contains($text)) ('Documento perdido: ' + $text)
        }
        Assert-That (-not $installed.Contains('gentle-ai:agent-routing') -and -not $installed.Contains('gentle-ai:sdd-orchestrator')) 'Orquestador Gentle aún activo.'
        [IO.File]::WriteAllText($target, $installed.Replace('personal middle','changed inside previous layout'))
        $snapshot = Snapshot $homePath
        $message = Run-Script 'rollback' $homePath @('-Apply') $false
        Assert-That ($message.Contains('CHULI_GENTLE_ROLLBACK_CONFLICT') -and (Snapshot $homePath) -eq $snapshot) 'Rollback ambiguo escribió o no devolvió diagnóstico.'
        [IO.File]::WriteAllText($target,$installed)
        $null = Run-Script 'rollback' $homePath @('-Apply')
        Assert-That ((Hash $target) -eq $original) 'Rollback no restauró los bytes de Gentle.'
        $null = Run-Script 'install' $homePath @('-AdoptGentleRouting','-Apply')
        [IO.File]::AppendAllText($target, 'personal post-install note')
        $null = Run-Script 'rollback' $homePath @('-Apply')
        Assert-That ([IO.File]::ReadAllText($target) -eq ($source + 'personal post-install note')) 'Rollback perdió la nota inequívoca agregada al final.'
    }
    Case 'gentle-memory-kept-then-replaced-and-restored' {
        param($homePath)
        $target = Join-Path $homePath 'AGENTS.md'
        $source = "my rules`r`n<!-- gentle-ai:persona -->`r`nmy persona`r`n<!-- /gentle-ai:persona -->`r`n" +
            "<!-- gentle-ai:engram-protocol -->`r`nsave everything`r`n<!-- /gentle-ai:engram-protocol -->`r`npersonal tail`r`n"
        Write-Fixture $target $source
        $original = Hash $target
        $before = Snapshot $homePath
        $plan = Run-Script 'install' $homePath @()
        Assert-That ($plan.Contains('CHULI_GENTLE_MEMORY') -and (Snapshot $homePath) -eq $before) 'La vista previa no informó la memoria ajena o escribió.'
        $null = Run-Script 'install' $homePath @('-AdoptGentleMemory')
        Assert-That ((Snapshot $homePath) -eq $before) 'La vista previa del reemplazo escribió.'
        $null = Run-Script 'install' $homePath @('-AdoptGentleMemory','-Apply')
        $null = Run-Script 'verify' $homePath
        Assert-That ((Hash (Join-Path (Read-State $homePath).backup_dir 'AGENTS.md')) -eq $original) 'No se respaldó el original exacto.'
        $installed = [IO.File]::ReadAllText($target)
        foreach ($text in @('my rules','gentle-ai:persona','personal tail','chuli:orchestrator')) {
            Assert-That ($installed.Contains($text)) ('Contenido perdido: ' + $text)
        }
        Assert-That (-not $installed.Contains('gentle-ai:engram-protocol')) 'Las reglas de memoria ajenas siguen activas.'
        $null = Run-Script 'rollback' $homePath @('-Apply')
        Assert-That ((Hash $target) -eq $original) 'Rollback no restauró los bytes originales.'
    }
    Case 'gentle-memory-replacement-reports-customized-chuli-block' {
        param($homePath)
        $target = Join-Path $homePath 'AGENTS.md'
        Write-Fixture $target ("<!-- gentle-ai:engram-protocol -->`r`nsave everything`r`n<!-- /gentle-ai:engram-protocol -->`r`n" +
            "<!-- chuli:orchestrator -->`r`nmy edited rules`r`n<!-- /chuli:orchestrator -->`r`n")
        $plan = Run-Script 'install' $homePath @('-AdoptGentleMemory')
        Assert-That ($plan.Contains('customized Chuli block') -and $plan.Contains('engram-protocol')) 'El plan no avisa que las reglas de Chuli personalizadas quedan sin actualizar.'
    }
    Case 'malformed-gentle-memory-not-replaced' {
        param($homePath)
        Write-Fixture (Join-Path $homePath 'AGENTS.md') '<!-- gentle-ai:engram-protocol -->'
        $snapshot = Snapshot $homePath
        $message = Run-Script 'install' $homePath @('-AdoptGentleMemory','-Apply') $false
        Assert-That ($message.Contains('CHULI_GENTLE_AMBIGUOUS') -and (Snapshot $homePath) -eq $snapshot) 'Se reemplazó un bloque ambiguo.'
    }
    Case 'malformed-gentle-not-adopted' {
        param($homePath)
        Write-Fixture (Join-Path $homePath 'AGENTS.md') '<!-- gentle-ai:orchestrator -->'
        $snapshot = Snapshot $homePath
        $message = Run-Script 'install' $homePath @('-AdoptGentleRouting','-Apply') $false
        Assert-That ($message.Contains('CHULI_GENTLE_AMBIGUOUS') -and (Snapshot $homePath) -eq $snapshot) 'Se adoptó un bloque ambiguo.'
    }
    Case 'tampered-skill-reference-fails-verification' {
        param($homePath)
        $null = Run-Script 'install' $homePath @('-Apply')
        $target = Join-Path $homePath 'skills/skill-creator/references/skill-style-guide.md'
        [IO.File]::AppendAllText($target,'edited')
        $null = Run-Script 'verify' $homePath @() $false
        $null = Run-Script 'install' $homePath @('-Apply')
        $null = Run-Script 'verify' $homePath
        Assert-That ([IO.File]::ReadAllText($target).EndsWith('edited')) 'La actualización perdió una referencia personalizada.'
    }
    if ($failures.Count -gt 0) { throw ('TTP RESOURCE TESTS FAILED: ' + ($failures -join '; ')) }
    $global:LASTEXITCODE = 0
    Write-Output 'TTP RESOURCE TESTS OK'
} finally {
    # Resolve and check the absolute deletion target immediately before recursive cleanup.
    if (Test-Path -LiteralPath $sandbox) {
        $resolved = (Resolve-Path -LiteralPath $sandbox).ProviderPath
        $allowed = $tempParent.TrimEnd('\','/') + [IO.Path]::DirectorySeparatorChar
        Assert-That ($resolved.StartsWith($allowed, [StringComparison]::OrdinalIgnoreCase)) 'Cleanup fuera de TEMP rechazado.'
        Assert-That ((Split-Path -Leaf $resolved) -match '^codex-ttp-resources-[a-f0-9]{32}$') 'Cleanup sin prefijo propio rechazado.'
        Remove-Item -LiteralPath $resolved -Recurse -Force
    }
}
