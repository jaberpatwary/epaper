<#
Sets up the e-paper's night pre-setting on this computer (tools\preset.ps1):
a preset token in .env when there is none (EPAPER_PRESET_TOKEN, a random 64
hex digits, never written out; restart the e-paper after: docker compose up
-d epaper), and the Scheduled Task "DailyStar e-paper preset", which runs it
every half hour, from 00:05, while this Windows user is signed in (as Docker
Desktop, which runs the e-paper, needs).

  powershell -ExecutionPolicy Bypass -File tools\preset-install.ps1           # set up
  powershell -ExecutionPolicy Bypass -File tools\preset-install.ps1 -Remove   # take the task away
#>
param([switch]$Remove)
$name = 'DailyStar e-paper preset'
if ($Remove) {
  Unregister-ScheduledTask -TaskName $name -Confirm:$false -ErrorAction SilentlyContinue
  "The task ""$name"" is taken away."
  return
}
$root = Split-Path -Parent $PSScriptRoot
$envFile = Join-Path $root '.env'
$has = (Test-Path $envFile) -and (Select-String -Path $envFile -Pattern '^\s*EPAPER_PRESET_TOKEN\s*=\s*\S' -Quiet)
if (-not $has) {
  $bytes = New-Object byte[] 32
  [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
  $raw = if (Test-Path $envFile) { [IO.File]::ReadAllText($envFile) } else { '' }
  $raw = [regex]::Replace($raw, '(?m)^\s*EPAPER_PRESET_TOKEN\s*=\s*\r?\n', '')
  if ($raw.Length -gt 0 -and -not $raw.EndsWith("`n")) { $raw += "`n" }
  $raw += "# The night's pre-setting on this computer (tools/preset.ps1): its token.`nEPAPER_PRESET_TOKEN=" + (-join ($bytes | ForEach-Object { $_.ToString('x2') })) + "`n"
  [IO.File]::WriteAllText($envFile, $raw, (New-Object Text.UTF8Encoding $false))
  'A preset token is in .env now: restart the e-paper (docker compose up -d epaper) for it to know it.'
}
$vbs = Join-Path $PSScriptRoot 'preset.vbs'
$action = New-ScheduledTaskAction -Execute 'wscript.exe' -Argument ('//B //Nologo "' + $vbs + '"') -WorkingDirectory $root
$trigger = New-ScheduledTaskTrigger -Daily -At '00:05'
$trigger.Repetition = (New-ScheduledTaskTrigger -Once -At '00:05' -RepetitionInterval (New-TimeSpan -Minutes 30) -RepetitionDuration (New-TimeSpan -Days 1)).Repetition
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -MultipleInstances IgnoreNew -ExecutionTimeLimit (New-TimeSpan -Minutes 50) `
  -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
$principal = New-ScheduledTaskPrincipal -UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) -LogonType Interactive -RunLevel Limited
[void](Register-ScheduledTask -TaskName $name -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force `
  -Description 'The Daily Star e-paper (localhost:8083): sets the latest editions'' pages and makes their PDFs, for every reader (tools\preset.ps1).')
"The task ""$name"" runs tools\preset.ps1 every half hour. Its log: $env:LOCALAPPDATA\DailyStarEpaper\preset.log"
