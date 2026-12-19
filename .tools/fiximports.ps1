param([string]$dir, [string]$module = 'gowebframewidgets')
# Rebuilds the import block of every .go file in $dir from the identifiers it uses.
$u = New-Object System.Text.UTF8Encoding($false)
$fw = 'github.com/monstercameron/GoWebFrameWerks'
$known = [ordered]@{
  'context' = 'context'; 'strconv' = 'strconv'; 'strings' = 'strings'; 'time' = 'time'; 'syscall/js' = $null
}
$std = @(@('context', 'context'), @('strconv', 'strconv'), @('strings', 'strings'), @('time', 'time'), @('math', 'math'))
$third = @(
  @('a11y', "$fw/a11y"), @('anim', "$fw/anim"), @('app', "$fw/app"), @('css', "$fw/css"), @('h', "$fw/h"),
  @('i18n', "$fw/i18n"), @('router', "$fw/router"), @('rx', "$fw/rx"), @('graphics', "$fw/web/graphics")
)
$local = @(@('ds', "$module/ds"), @('kit', "$module/kit"), @('widgets', "$module/widgets"), @('version', "$module/version"), @('pages', "$module/pages"), @('shared', "$module/shared"))
Get-ChildItem $dir -Filter *.go | ForEach-Object {
  $t = [IO.File]::ReadAllText($_.FullName, $u)
  if ($t.Length -gt 0 -and [int]$t[0] -eq 0xFEFF) { $t = $t.Substring(1) }
  # strip the existing import block(s)
  $t = [regex]::Replace($t, '(?s)\nimport \(.*?\n\)\n', "`n")
  $t = [regex]::Replace($t, '(?m)^import "[^"]+"\r?\n', '')
  # body without comments/strings is overkill; a simple word match is enough here
  $stdI = @(); foreach ($p in $std) { if ($t -match ('\b' + $p[0] + '\.[A-Z]')) { $stdI += $p[1] } }
  $thirdI = @(); foreach ($p in $third) { if ($t -match ('\b' + $p[0] + '\.[A-Za-z]')) { $thirdI += $p[1] } }
  $localI = @(); foreach ($p in $local) { if ($t -match ('\b' + $p[0] + '\.[A-Z]') -and $_.Directory.Name -ne $p[0]) { $localI += $p[1] } }
  $blocks = @()
  if ($stdI) { $blocks += (($stdI | ForEach-Object { "`t`"$_`"" }) -join "`n") }
  if ($thirdI) { $blocks += (($thirdI | ForEach-Object { "`t`"$_`"" }) -join "`n") }
  if ($localI) { $blocks += (($localI | ForEach-Object { "`t`"$_`"" }) -join "`n") }
  $imp = ''
  if ($blocks) { $imp = "`nimport (`n" + ($blocks -join "`n`n") + "`n)`n" }
  # insert after the package clause (and any build constraint / doc stays above)
  $t = [regex]::Replace($t, '(?m)^(package \w+)\r?\n', ('$1' + "`n" + $imp), 1)
  [IO.File]::WriteAllText($_.FullName, $t, $u)
}
"imports rebuilt for $dir"
