$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

function Invoke-Checked([string] $Program, [string[]] $Arguments) {
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program 退出码为 $LASTEXITCODE" }
}

$repo = Split-Path $PSScriptRoot
$exe = Get-Item -LiteralPath (Join-Path $repo 'build/Hush.exe')
$version = $exe.VersionInfo.ProductVersion
if ($version -cnotmatch '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$' -or
    $exe.VersionInfo.CompanyName -cne 'BeyondXinXin' -or $exe.VersionInfo.ProductName -cne 'Hush') {
    throw 'build/Hush.exe 的产品信息或版本无效'
}
$leaf = "Hush-$version-windows-x64.exe"
$sha = (Get-FileHash -LiteralPath $exe.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
$manifest = [ordered]@{version = $version; size = $exe.Length; sha256 = $sha}
$server = 'codexport-server'
$connection = @('-F', (Join-Path $env:USERPROFILE '.ssh/codexport-deploy.conf'), '-o', 'BatchMode=yes', '-o', 'StrictHostKeyChecking=yes')
$id = [guid]::NewGuid().ToString('N')
$stage = "uploads/hush/$id"
$temp = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) "Hush-publish-$id")
$json = Join-Path $temp.FullName 'Hush-latest.json'
$remoteScript = Join-Path $temp.FullName 'publish.sh'
$download = Join-Path $temp.FullName $leaf
try {
    [IO.File]::WriteAllText($json, ($manifest | ConvertTo-Json -Compress))
    [IO.File]::WriteAllText($remoteScript, [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'publish.sh')).Replace("`r`n", "`n"))
    $jsonSha = (Get-FileHash -LiteralPath $json).Hash.ToLowerInvariant()
    Invoke-Checked 'ssh' ($connection + @($server, "mkdir -p $stage"))
    Invoke-Checked 'scp' ($connection + @($exe.FullName, "${server}:$stage/$leaf"))
    Invoke-Checked 'scp' ($connection + @($json, $remoteScript, "${server}:$stage/"))
    $publishCommand = 'cd /opt/codexport/downloads && sh "$HOME/{0}/publish.sh" "$HOME/{0}" {1} {2} {3}' -f $stage, $version, $sha, $jsonSha
    Invoke-Checked 'ssh' ($connection + @($server, $publishCommand))
    $base = 'https://codex.beyondxin.com:62897/downloads'
    $public = Invoke-RestMethod -Uri "$base/Hush-latest.json" -Headers @{'Cache-Control' = 'no-cache'}
    if ($public.version -cne $version -or $public.sha256 -cne $sha -or $public.size -ne $exe.Length) {
        throw '公开版本清单校验失败'
    }
    Invoke-WebRequest -Uri "$base/$leaf" -OutFile $download
    if ((Get-FileHash -LiteralPath $download).Hash -ine $sha) { throw '公开下载文件校验失败' }
    Write-Output "已发布 Hush $version  $base/$leaf"
} finally {
    foreach ($file in @($download, $remoteScript, $json)) {
        if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file }
    }
    Remove-Item -LiteralPath $temp.FullName
}
