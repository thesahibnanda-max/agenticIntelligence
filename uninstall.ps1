& {
    param([switch]$Yes)
    $ErrorActionPreference = 'Stop'
    $data = Join-Path $env:USERPROFILE 'agenticIntelligence'
    $cache = Join-Path $env:LOCALAPPDATA 'agenticIntelligence'
    $directory = Join-Path $env:LOCALAPPDATA 'Programs\agenticIntelligence'
    $program = Join-Path $directory 'agenticIntelligence.exe'
    $programs = Join-Path $data 'programs'

    function Stop-Everything {
        foreach ($attempt in 1..40) {
            $running = @(Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.Path -and ($_.Path -eq $program -or $_.Path.StartsWith("$programs\", [StringComparison]::OrdinalIgnoreCase)) })
            if ($running.Count -eq 0) {
                return
            }
            $running | Sort-Object { $_.Path -ne $program } | Stop-Process -Force -ErrorAction SilentlyContinue
            Start-Sleep -Milliseconds 250
        }
        throw 'It could not be stopped. Nothing was deleted.'
    }

    if (-not $Yes) {
        Write-Host 'This removes agenticIntelligence and everything it recorded and learned. It cannot be undone.'
        if ((Read-Host 'Type yes to continue') -ne 'yes') {
            Write-Host 'Nothing was deleted.'
            return
        }
    }

    Stop-Everything
    $remover = @($program, (Join-Path $programs 'hookRegistration.exe')) | Where-Object { Test-Path $_ } | Select-Object -First 1
    if ($remover) {
        & $remover remove
        if ($LASTEXITCODE -ne 0) {
            throw 'Its hooks could not be taken out of your AI agent, see the message above. Nothing was deleted.'
        }
    } else {
        $claude = if ($env:CLAUDE_CONFIG_DIR) { $env:CLAUDE_CONFIG_DIR } else { Join-Path $env:USERPROFILE '.claude' }
        $settings = Join-Path $claude 'settings.json'
        if ((Test-Path $settings) -and (Select-String -Path $settings -Pattern 'agenticintelligence-hook' -SimpleMatch -Quiet)) {
            throw 'Its hooks are still in Claude Code, but the program that removes them is gone. Install it again, then uninstall it. Nothing was deleted.'
        }
    }
    Stop-Everything

    foreach ($name in 'analysis', 'backups', 'bin', 'intelligence', 'logs', 'programs', 'repository', 'scores', 'ui', 'usage', 'ignore.json', 'session-project-mapping.json') {
        $path = Join-Path $data $name
        if (Test-Path $path) {
            Remove-Item -Path $path -Recurse -Force
        }
    }
    if (Test-Path $data) {
        if (Get-ChildItem -Path $data -Force) {
            Write-Host "$data was kept, because it has files that are not from agenticIntelligence."
        } else {
            Remove-Item -Path $data -Force
        }
    }
    foreach ($path in $cache, $directory) {
        if (Test-Path $path) {
            Remove-Item -Path $path -Recurse -Force
        }
    }
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    $userPath = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    if (($userPath -split ';') -contains $directory) {
        $key.SetValue('Path', (@($userPath -split ';' | Where-Object { $_ -and $_ -ne $directory }) -join ';'), 'ExpandString')
        [Environment]::SetEnvironmentVariable('AGENTIC_INTELLIGENCE_INSTALLED', $null, 'User')
    }
    $key.Close()
    Write-Host 'agenticIntelligence and all its data are gone.'
} @args
