# Installs blak on Windows, for your user account only:
#   irm https://raw.githubusercontent.com/Ssaava/blak/main/install.ps1 | iex
# For a particular version, first run: $env:BLAK_VERSION = "v0.1.0"
& {
    $ErrorActionPreference = "Stop"
    $ProgressPreference = "SilentlyContinue"
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = "https://github.com/Ssaava/blak"
    if ($env:BLAK_URL) { $url = $env:BLAK_URL }   # used by the automatic tests
    elseif ($env:BLAK_VERSION) { $url = "$repo/releases/download/$env:BLAK_VERSION" }
    else { $url = "$repo/releases/latest/download" }

    $cpu = "intel"
    if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64" -or $env:PROCESSOR_ARCHITEW6432 -eq "ARM64") { $cpu = "arm" }
    $file = "blak-windows-$cpu.exe"
    $dir = Join-Path $env:LOCALAPPDATA "Programs\blak"
    New-Item -ItemType Directory -Force $dir | Out-Null
    $new = Join-Path $dir "blak-new.exe"
    $sums = Join-Path $dir "checksums.txt"

    Write-Host "Downloading $file..."
    try {
        Invoke-WebRequest -UseBasicParsing "$url/$file" -OutFile $new
        Invoke-WebRequest -UseBasicParsing "$url/checksums.txt" -OutFile $sums
        $want = Get-Content $sums | ForEach-Object {
            $parts = $_ -split "\s+"
            if ($parts[1].TrimStart("*") -eq $file) { $parts[0] }
        }
        if (-not $want -or (Get-FileHash $new -Algorithm SHA256).Hash -ne $want) {
            throw "The download is damaged, please try again."
        }
        Move-Item -Force $new (Join-Path $dir "blak.exe")
    } finally {
        Remove-Item $new, $sums -ErrorAction SilentlyContinue
    }

    $path = [string][Environment]::GetEnvironmentVariable("Path", "User")
    if (($path -split ";") -notcontains $dir) {
        [Environment]::SetEnvironmentVariable("Path", ($path.TrimEnd(";") + ";" + $dir).TrimStart(";"), "User")
    }
    if (($env:Path -split ";") -notcontains $dir) { $env:Path += ";$dir" }

    & (Join-Path $dir "blak.exe") --version
    Write-Host "Installed. Type: blak"
}
