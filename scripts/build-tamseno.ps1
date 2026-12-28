#Requires -Version 7.2
# Build a Windows x64 preview from a verified companion archive.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][ValidatePattern('^v\d+\.\d+\.\d+-alpha\.\d+$')][string]$Tag,
    [Parameter(Mandatory)][ValidatePattern('^[a-f0-9]{7,40}(-p[1-9]\d*)?$')][string]$Runtime,
    [Parameter(Mandatory)][string]$RuntimeDir,
    [ValidateRange(1, 6)][int]$Jobs = 6
)
$ErrorActionPreference = 'Stop'
function Invoke-BuildStep([string]$Tool, [string[]]$Arguments) {
    & $Tool @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Tool failed ($LASTEXITCODE)" }
}
$root = Split-Path $PSScriptRoot -Parent
$archive = "reims-runtime-win-x64-$Runtime.tar.zst"
$file = Get-Item -LiteralPath (Join-Path $RuntimeDir $archive)
$digest = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
$expected = Get-Content -LiteralPath (Join-Path $RuntimeDir 'SHA256SUMS.txt')
if ($expected -cnotcontains "$digest  $archive") { throw 'Invalid runtime digest' }
$dir = Join-Path $root ".debug/runs/tamseno/$Tag"
$pack = Join-Path $dir 'full'
$name = "reims-go-$Tag-windows-amd64"
$exe = "$name.exe"
$zip = "$name-full.zip"
$flags = @{
    GOFLAGS = "-p=$Jobs"; GOMAXPROCS = "$Jobs"; CGO_ENABLED = '0'
    CARGO_BUILD_JOBS = "$Jobs"; REIMS_BUILD_JOBS = "$Jobs"; REIMS_NINJA_JOBS = "$Jobs"
    REIMS_RUSTC_THREADS = '4'; RAYON_NUM_THREADS = "$Jobs"
    RUSTFLAGS = '-Zthreads=4'; RUSTC_WRAPPER = 'sccache'
    GOCACHE = (Join-Path $root '.debug/cache/go-build')
    REIMS_GO_LOCATION_FILE = (Join-Path $dir 'check/location.json')
    REIMS_GO_DATA_ROOT = (Join-Path $dir 'check/data')
}
$previous = @{}
Push-Location -LiteralPath $root
try {
    foreach ($entry in $flags.GetEnumerator()) {
        $previous[$entry.Key] = [Environment]::GetEnvironmentVariable($entry.Key, 'Process')
        [Environment]::SetEnvironmentVariable($entry.Key, $entry.Value, 'Process')
    }
    New-Item -ItemType Directory -Path $pack -Force | Out-Null
    $wails = Join-Path $root '.debug/cache/bin/wails.exe'
    if (!(Test-Path -LiteralPath $wails)) { $wails = 'wails.exe' }
    $pkg = 'github.com/Nwflower/reims-go/internal'
    $ld = "-s -w -X $pkg/version.Version=$Tag -X $pkg/runtime.CompanionCommit=$Runtime -X $pkg/runtime.CompanionSHA256=$digest"
    Push-Location frontend
    try { Invoke-BuildStep node @('--run', 'bundle') } finally { Pop-Location }
    Invoke-BuildStep $wails @('build', '-s', '-m', '-skipbindings', '-trimpath', '-ldflags', $ld, '-o', $exe)
    $client = Join-Path $dir $exe
    Copy-Item -LiteralPath "build/bin/$exe" -Destination $client
    & ./scripts/check-release-artifact.ps1 -Executable $client -Version $Tag
    Copy-Item -LiteralPath $client, $file.FullName, 'LICENSE', 'NOTICE.md', 'TAMSENO.md' -Destination $pack
    $members = @($exe, $archive, 'LICENSE', 'NOTICE.md', 'TAMSENO.md')
    $paths = @($members | ForEach-Object { Join-Path $pack $_ })
    if ((Get-FileHash -LiteralPath $paths[1]).Hash.ToLowerInvariant() -cne $digest) { throw 'Companion changed during build' }
    $out = Join-Path $dir $zip
    Compress-Archive -LiteralPath $paths -DestinationPath $out -CompressionLevel Optimal -Force
    $bundle = [IO.Compression.ZipFile]::OpenRead($out)
    try {
        if (Compare-Object $members @($bundle.Entries.FullName) -CaseSensitive) { throw 'Unexpected archive contents' }
        foreach ($member in $members) {
            $stream = $bundle.GetEntry($member).Open()
            try {
                $hash = (Get-FileHash -InputStream $stream).Hash
                if ($hash -ne (Get-FileHash -LiteralPath (Join-Path $pack $member)).Hash) { throw "Bad ZIP member $member" }
            } finally { $stream.Dispose() }
        }
    } finally { $bundle.Dispose() }
    $lines = @(Get-Item -LiteralPath $client, $out | ForEach-Object {
        "$((Get-FileHash -LiteralPath $_.FullName).Hash.ToLowerInvariant())  $($_.Name)"
    })
    [IO.File]::WriteAllLines((Join-Path $dir 'SHA256SUMS.txt'), $lines, [Text.UTF8Encoding]::new($false))
    $lines
} finally {
    foreach ($entry in $previous.GetEnumerator()) {
        [Environment]::SetEnvironmentVariable($entry.Key, $entry.Value, 'Process')
    }
    Pop-Location
}
