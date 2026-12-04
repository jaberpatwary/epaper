' Runs tools\preset.ps1 (the e-paper's night pre-setting) with no window:
' the Scheduled Task "DailyStar e-paper preset" starts it every half hour.
Dim shell, dir
Set shell = CreateObject("WScript.Shell")
dir = CreateObject("Scripting.FileSystemObject").GetParentFolderName(WScript.ScriptFullName)
shell.Run "powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File """ & dir & "\preset.ps1""", 0, True
