# 上游移植可追溯性审计（A/B/C/D 分级）
#
# 用途：判断本地 backend 的 go 代码有多少能追溯到源仓库 W，多少是本地自写（需人工审）。
# 判定逻辑：对每个待审文件，按路径映射在 W 的冻结 SHA 下找同路径文件，逐行归一化比对。
#
# 分级：
#   A = W 有对应文件，去掉 import 映射后逐行一致（机器可证同源）
#   B = W 有对应文件，但有非 import 差异（需逐条看是否为适配点或裁剪）
#   C = W 无对应文件（纯本地实现或改名，无法机器比对，必须人工审）
#
# 用法（仓库根目录执行）：
#   pwsh -File tools/check-port-trace.ps1 -W <W仓库路径> -Sha <W SHA> -Commits 38a05f71b,a0e7cd4ba
#
# 输出：控制台表格 + docs/upstream-audit-<date>/trace-report.csv

param(
    [Parameter(Mandatory = $true)][string]$W,
    [Parameter(Mandatory = $true)][string]$Sha,
    [string]$Commits = "38a05f71b,a0e7cd4ba",
    [string]$OutDir = "docs/upstream-audit-20261125"
)

$ErrorActionPreference = "Stop"
$repoRoot = (Get-Location).Path

# W -> L 路径反转（L 路径 -> W 路径）
function ConvertTo-WPath([string]$p) {
    $p = $p -replace '^backend/internal/application/service/', 'backend/internal/service/'
    $p = $p -replace '^backend/internal/infrastructure/repository/', 'backend/internal/repository/'
    $p = $p -replace '^backend/internal/transport/http/handler/', 'backend/internal/handler/'
    $p = $p -replace '^backend/internal/transport/http/server/', 'backend/internal/server/'
    $p = $p -replace '^backend/internal/shared/', 'backend/internal/pkg/'
    $p = $p -replace '^backend/internal/platform/config/', 'backend/internal/config/'
    return $p
}

# import 前缀归一化：W 与 L 的模块根统一成占位符，使路径映射差异不计入“语义差异”
function Normalize-Import([string]$line) {
    $line = $line -replace 'github\.com/Wei-Shaw/sub2api/internal/pkg/', '@@SHARED@@/'
    $line = $line -replace 'github\.com/DR-lin-eng/sub2api-no2api/internal/shared/', '@@SHARED@@/'
    $line = $line -replace 'github\.com/Wei-Shaw/sub2api/internal/service', '@@SVC@@'
    $line = $line -replace 'github\.com/DR-lin-eng/sub2api-no2api/internal/application/service', '@@SVC@@'
    $line = $line -replace 'github\.com/Wei-Shaw/sub2api/internal/config', '@@CONFIG@@'
    $line = $line -replace 'github\.com/DR-lin-eng/sub2api-no2api/internal/platform/config', '@@CONFIG@@'
    $line = $line -replace 'github\.com/Wei-Shaw/sub2api/internal/server', '@@SERVER@@'
    $line = $line -replace 'github\.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server', '@@SERVER@@'
    $line = $line -replace 'github\.com/Wei-Shaw/sub2api/ent', '@@ENT@@'
    $line = $line -replace 'github\.com/DR-lin-eng/sub2api-no2api/ent', '@@ENT@@'
    $line = $line -replace 'github\.com/Wei-Shaw/sub2api/', '@@ROOT@@/'
    $line = $line -replace 'github\.com/DR-lin-eng/sub2api-no2api/', '@@ROOT@@/'
    return $line
}

function Test-Meaningful([string]$line) {
    $t = $line.Trim()
    return ($t -ne '' -and -not $t.StartsWith('//'))
}

$commitList = $Commits -split ',' | ForEach-Object { $_.Trim() }
$files = @()
foreach ($c in $commitList) {
    $files += git show --diff-filter=A --name-only --format='' $c | Where-Object { $_ -match '^backend/.*\.go$' }
}
$files = $files | Sort-Object -Unique

$rows = @()
foreach ($f in $files) {
    $localFull = Join-Path $repoRoot $f
    if (-not (Test-Path $localFull)) { continue }

    $wPath = ConvertTo-WPath $f
    $wRaw = git -C $W show "${Sha}:$wPath" 2>$null
    $wExists = ($LASTEXITCODE -eq 0 -and $wRaw)

    if (-not $wExists) {
        $rows += [pscustomobject]@{
            File = $f; Grade = 'C'; WLines = 0; LLines = (Get-Content $localFull).Count
            OnlyW = 0; OnlyL = 0; Verdict = 'W 无对应文件，纯本地实现，必须人工审'
        }
        continue
    }

    $wn = $wRaw | ForEach-Object { Normalize-Import $_ }
    $ln = (Get-Content $localFull) | ForEach-Object { Normalize-Import $_ }

    $onlyW = @($wn | Where-Object { (Test-Meaningful $_) -and ($_ -notin $ln) })
    $onlyL = @($ln | Where-Object { (Test-Meaningful $_) -and ($_ -notin $wn) })

    $grade = if ($onlyW.Count -eq 0 -and $onlyL.Count -eq 0) { 'A' }
             elseif ($onlyW.Count -eq 0) { 'B' }
             else { 'B' }

    $verdict = if ($grade -eq 'A') { '逐行一致（去 import 归一化后）' }
               elseif ($onlyW.Count -gt 0) { "W 有 $($onlyW.Count) 行本地没有（疑似裁剪，须逐条解释）" }
               else { "本地多 $($onlyL.Count) 行（可能是适配或本地扩展，须逐条解释）" }

    $rows += [pscustomobject]@{
        File = $f; Grade = $grade; WLines = $wn.Count; LLines = $ln.Count
        OnlyW = $onlyW.Count; OnlyL = $onlyL.Count; Verdict = $verdict
    }
}

# 输出
$rows | Sort-Object Grade, File | Format-Table Grade, @{n = 'W行'; e = { $_.WLines } }, @{n = 'L行'; e = { $_.LLines } }, @{n = '仅W'; e = { $_.OnlyW } }, @{n = '仅L'; e = { $_.OnlyL } }, File -AutoSize | Out-String -Width 200

""
"=== 分级统计 ==="
$rows | Group-Object Grade | Sort-Object Name | ForEach-Object {
    "{0}: {1} 个文件" -f $_.Name, $_.Count
}
""
"=== 需要人工审的（分级 B 且 仅W>0，或分级 C）==="
$needReview = $rows | Where-Object { $_.Grade -eq 'C' -or ($_.Grade -eq 'B' -and $_.OnlyW -gt 0) }
if ($needReview) {
    $needReview | Format-Table Grade, @{n = '仅W'; e = { $_.OnlyW } }, File, Verdict -AutoSize | Out-String -Width 200
    "合计 $($needReview.Count) 个必须人工审"
} else {
    "无"
}

if (-not (Test-Path $OutDir)) { New-Item -ItemType Directory -Force -Path $OutDir | Out-Null }
$csv = Join-Path $OutDir 'trace-report.csv'
$rows | Sort-Object Grade, File | Export-Csv -Path $csv -NoTypeInformation -Encoding UTF8
""
"已写入：$csv"
