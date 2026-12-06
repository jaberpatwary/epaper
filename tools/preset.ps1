<#
The night's pre-setting of The Daily Star e-paper (docs/DS_EPAPER.md,
"Opening fast"). Headless Chrome on this computer opens each edition the
e-paper says is due (/epaper/preset/due: the latest editions not set as they
are laid out now, or with no PDF), lets epaper.js set its pages (it gives
them to the e-paper), then prints the edition to PDF and gives the e-paper
that too. Every reader is then given the pages as set (no ten seconds, or a
minute on a slow phone, of setting them) and the PDF button saves the PDF.

It carries the e-paper's preset token (EPAPER_PRESET_TOKEN in .env, which it
never writes out). Run by the Scheduled Task "DailyStar e-paper preset" every
half hour (tools\preset-install.ps1); with nothing due it does nothing. Its
log: %LOCALAPPDATA%\DailyStarEpaper\preset.log.

  powershell -ExecutionPolicy Bypass -File tools\preset.ps1 [-Date 2026-12-04]
#>
param([string]$Base = 'http://localhost:8083', [string]$Date = '', [int]$Port = 9466)

$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path $env:LOCALAPPDATA 'DailyStarEpaper'
New-Item -ItemType Directory -Force $work | Out-Null
$logFile = Join-Path $work 'preset.log'
function Log([string]$m) {
  $line = (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + '  ' + $m
  Add-Content -Path $logFile -Value $line -Encoding UTF8
  Write-Output $line
}

# The token, from the e-paper's .env.
$token = ''
$envFile = Join-Path $root '.env'
if (Test-Path $envFile) {
  foreach ($l in [IO.File]::ReadAllLines($envFile)) {
    if ($l -match '^\s*EPAPER_PRESET_TOKEN\s*=\s*(.*?)\s*$') { $token = $Matches[1].Trim('"', "'") }
  }
}
if (-not $token) { Log 'No EPAPER_PRESET_TOKEN in .env: nothing done (tools\preset-install.ps1 makes one).'; exit 0 }
$headers = @{ 'X-Preset-Token' = $token }

# What is due (the e-paper not running: nothing). (Windows PowerShell gives a
# JSON list as one object: each date is taken out of it.)
try { $resp = Invoke-RestMethod -Uri "$Base/epaper/preset/due" -Headers $headers -TimeoutSec 30 -UseBasicParsing }
catch { exit 0 }
if ($Date) { $resp = @($Date) }
$due = @()
foreach ($x in @($resp)) { foreach ($y in @($x)) { if ("$y" -match '^\d{4}-\d{2}-\d{2}$') { $due += "$y" } } }
if (-not $due.Count) { exit 0 }

$chrome = @("$env:ProgramFiles\Google\Chrome\Application\chrome.exe", "${env:ProgramFiles(x86)}\Google\Chrome\Application\chrome.exe",
  "$env:LOCALAPPDATA\Google\Chrome\Application\chrome.exe", "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe",
  "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $chrome) { Log 'No Chrome (or Edge) on this computer: nothing done.'; exit 1 }

$prof = Join-Path $work 'chrome'
$proc = Start-Process -FilePath $chrome -PassThru -WindowStyle Hidden -ArgumentList @('--headless=new', '--disable-gpu', '--no-first-run',
  '--no-default-browser-check', "--remote-debugging-port=$Port", "--user-data-dir=$prof", '--window-size=1366,900', 'about:blank')
$sock = $null
try {
  $ws = $null
  for ($i = 0; $i -lt 40 -and -not $ws; $i++) {
    Start-Sleep -Milliseconds 250
    try { $ws = ((Invoke-RestMethod "http://127.0.0.1:$Port/json" -UseBasicParsing) | Where-Object { $_.type -eq 'page' } | Select-Object -First 1).webSocketDebuggerUrl } catch {}
  }
  if (-not $ws) { throw 'Chrome gave no page to drive' }
  $sock = New-Object System.Net.WebSockets.ClientWebSocket
  $ct = [Threading.CancellationToken]::None
  $sock.ConnectAsync([Uri]$ws, $ct).Wait()
  $script:n = 0
  # One DevTools command, and its answer (what comes between is passed by).
  function Cdp([string]$method, $params) {
    $script:n++
    $id = $script:n
    $msg = @{ id = $id; method = $method; params = $params } | ConvertTo-Json -Depth 8 -Compress
    $bytes = [Text.Encoding]::UTF8.GetBytes($msg)
    $sock.SendAsync((New-Object ArraySegment[byte] -ArgumentList (, $bytes)), 'Text', $true, $ct).Wait()
    while ($true) {
      $ms = New-Object IO.MemoryStream
      do {
        $buf = New-Object byte[] 1048576
        $r = $sock.ReceiveAsync((New-Object ArraySegment[byte] -ArgumentList (, $buf)), $ct).Result
        $ms.Write($buf, 0, $r.Count)
      } while (-not $r.EndOfMessage)
      $text = [Text.Encoding]::UTF8.GetString($ms.ToArray())
      if ($text.StartsWith('{"id":' + $id + ',')) {
        $o = $text | ConvertFrom-Json
        if ($o.error) { throw "$method : $($o.error.message)" }
        return $o.result
      }
    }
  }
  function Eval([string]$js) {
    $r = Cdp 'Runtime.evaluate' @{ expression = $js; returnByValue = $true; awaitPromise = $true }
    if ($r.exceptionDetails) { throw ('page: ' + $r.exceptionDetails.exception.description) }
    return $r.result.value
  }
  [void](Cdp 'Network.enable' @{})
  [void](Cdp 'Network.setExtraHTTPHeaders' @{ headers = $headers })
  [void](Cdp 'Emulation.setDeviceMetricsOverride' @{ width = 1366; height = 900; deviceScaleFactor = 1; mobile = $false })

  foreach ($d in $due) {
    $t0 = Get-Date
    $edate = [datetime]::ParseExact($d, 'yyyy-MM-dd', $null).ToString('dd/MM/yyyy', [Globalization.CultureInfo]::InvariantCulture)
    try {
      [void](Cdp 'Page.navigate' @{ url = "$Base/epaper/DhakaEdition?eid=1&edate=$([uri]::EscapeDataString($edate))&pgid=1&view=1" })
      Start-Sleep -Milliseconds 800
      # The pages set and given to the e-paper.
      $state = Eval @'
new Promise(function (ok) {
  var t0 = Date.now();
  (function poll() {
    var EP = window.EP || {};
    if (document.body && document.body.classList.contains('ep-set') && EP.kept && EP.kept !== 'sending')
      ok(JSON.stringify({ kept: EP.kept, key: EP.laidKey, date: EP.date, setMs: EP.setMs, errors: (window.EPerrors || []).length }));
    else if (Date.now() - t0 > 300000) ok(JSON.stringify({ kept: 'not set in 5 minutes', key: EP.laidKey || '' }));
    else setTimeout(poll, 250);
  })();
})
'@ | ConvertFrom-Json
      if ($state.date -and $state.date -ne $d) { throw "asked for $d, the e-paper opened $($state.date)" }
      if ($state.kept -ne 'ok') { throw "the pages were not kept: $($state.kept)" }
      $setS = [math]::Round($state.setMs / 1000, 1)
      # Every photo in, then the edition printed (A3, as the print style sets
      # it); with photos missing (the site or the network slow at night), no
      # PDF now: the edition stays due, and is printed at a later run.
      $photos = Eval @'
new Promise(function (ok) {
  var imgs = [].slice.call(document.querySelectorAll('.ep-pages img'));
  imgs.forEach(function (i) { i.loading = 'eager'; });
  var wait = imgs.filter(function (i) { return !i.complete; }).map(function (i) {
    return new Promise(function (r) { i.addEventListener('load', r); i.addEventListener('error', r); });
  });
  Promise.race([Promise.all(wait), new Promise(function (r) { setTimeout(r, 90000); })]).then(function () {
    ok(JSON.stringify({ n: imgs.length, missing: imgs.filter(function (i) { return !i.complete || !i.naturalWidth; }).length }));
  });
})
'@ | ConvertFrom-Json
      if ($photos.missing -gt [math]::Max(2, $photos.n / 10)) {
        throw "pages set in $setS s and kept; $($photos.missing) of $($photos.n) photos did not load: the PDF at a later run"
      }
      $pdf = Cdp 'Page.printToPDF' @{ printBackground = $true; preferCSSPageSize = $true; transferMode = 'ReturnAsStream' }
      $out = New-Object IO.MemoryStream
      do {
        $c = Cdp 'IO.read' @{ handle = $pdf.stream; size = 4194304 }
        if ($c.data) {
          # (Assigned, not given by an if: PowerShell would unroll the bytes.)
          if ($c.base64Encoded) { $b = [Convert]::FromBase64String($c.data) } else { $b = [Text.Encoding]::UTF8.GetBytes($c.data) }
          $out.Write($b, 0, $b.Length)
        }
      } while (-not $c.eof)
      [void](Cdp 'IO.close' @{ handle = $pdf.stream })
      $bytes = $out.ToArray()
      [void](Invoke-WebRequest -Uri "$Base/epaper/pdf?key=$([uri]::EscapeDataString($state.key))" -Method Post -Headers $headers `
          -ContentType 'application/pdf' -Body $bytes -TimeoutSec 300 -UseBasicParsing)
      $mb = [math]::Round($bytes.Length / 1MB, 1)
      Log "$d  pages set in $setS s and kept; PDF $mb MB kept ($([math]::Round(((Get-Date) - $t0).TotalSeconds)) s in all)"
    } catch {
      Log "$d  not done: $($_.Exception.Message)"
    }
  }
} catch {
  Log "pre-setting stopped: $($_.Exception.Message)"
} finally {
  if ($sock) { $sock.Dispose() }
  Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
  Get-CimInstance Win32_Process -Filter "Name='chrome.exe' OR Name='msedge.exe'" -ErrorAction SilentlyContinue |
    Where-Object { $_.CommandLine -and $_.CommandLine.Contains($prof) } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
}
