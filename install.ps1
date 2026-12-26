& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $repository = 'https://github.com/thesahibnanda-max/agenticIntelligence'
    $name = 'agenticIntelligence-windows-x64.exe'
    $directory = Join-Path $env:LOCALAPPDATA 'Programs\agenticIntelligence'
    $program = Join-Path $directory 'agenticIntelligence.exe'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    if (-not [Environment]::Is64BitOperatingSystem) {
        throw 'A 64-bit Windows is needed.'
    }

    $version = $env:AGENTIC_INTELLIGENCE_VERSION
    if (-not $version) {
        try {
            $version = (Invoke-RestMethod -Uri 'https://api.github.com/repos/thesahibnanda-max/agenticIntelligence/releases/latest').tag_name
        } catch {
            throw "No finished version could be found. Check your internet connection and $repository/releases"
        }
    }

    $work = Join-Path ([IO.Path]::GetTempPath()) ('agenticIntelligence-' + [Guid]::NewGuid())
    New-Item -ItemType Directory -Path $work, $directory -Force | Out-Null
    try {
        $checksums = Join-Path $work 'checksums.txt'
        Invoke-WebRequest -UseBasicParsing -Uri "$repository/releases/download/$version/checksums.txt" -OutFile $checksums
        $line = Get-Content $checksums | Where-Object { ($_ -split '\s+\*?')[1] -eq $name } | Select-Object -First 1
        if (-not $line) {
            throw "Version $version has no program for Windows."
        }
        $wanted = ($line -split '\s+')[0]

        if ((Test-Path $program) -and (Get-FileHash $program -Algorithm SHA256).Hash -eq $wanted) {
            Write-Host "You already have version $version."
        } else {
            if (Get-Process -Name 'agenticIntelligence' -ErrorAction SilentlyContinue) {
                throw 'agenticIntelligence is running. Stop it with Ctrl+C in its window, then try again.'
            }
            Write-Host "Downloading agenticIntelligence $version, this can take a minute"
            $download = Join-Path $work $name
            Invoke-WebRequest -UseBasicParsing -Uri "$repository/releases/download/$version/$name" -OutFile $download
            if ((Get-FileHash $download -Algorithm SHA256).Hash -ne $wanted) {
                throw 'The downloaded file is damaged. Nothing was changed, try again.'
            }
            Move-Item -Path $download -Destination $program -Force
            Write-Host "Installed in $program"
        }
    } finally {
        Remove-Item -Path $work -Recurse -Force -ErrorAction SilentlyContinue
    }

    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    $userPath = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    if (($userPath -split ';') -notcontains $directory) {
        $key.SetValue('Path', ((@($userPath -split ';' | Where-Object { $_ }) + $directory) -join ';'), 'ExpandString')
        [Environment]::SetEnvironmentVariable('AGENTIC_INTELLIGENCE_INSTALLED', $null, 'User')
    }
    $key.Close()
    if (($env:Path -split ';') -notcontains $directory) {
        $env:Path = "$env:Path;$directory"
    }

    if (-not (Test-Path (Join-Path $env:SystemRoot 'System32\vcruntime140.dll'))) {
        Write-Host ''
        Write-Host 'One Windows part from Microsoft is missing. Install it first, or it will not start:'
        Write-Host '  https://aka.ms/vs/17/release/vc_redist.x64.exe'
    }
    Write-Host ''
    Write-Host 'Start it with:  agenticIntelligence'
    Write-Host 'The first start adds its hooks to Claude Code. Your other settings stay as they are.'
}
