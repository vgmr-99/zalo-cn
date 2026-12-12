' Zalo PC 汉化守护进程（路径全部运行时探测，无硬编码用户目录）
' 用法：wscript.exe watch_zh.vbs [脚本路径] [pythonw.exe 路径]
' GUI 安装器会在 Startup 快捷方式里显式传入 pythonw 路径。
Option Explicit

Dim fso, shell, here, script, pyw, logPath, intervalMs, bootDelayMs

Set fso = CreateObject("Scripting.FileSystemObject")
Set shell = CreateObject("WScript.Shell")
here = fso.GetParentFolderName(WScript.ScriptFullName)
logPath = fso.BuildPath(here, "watchdog.log")

script = fso.BuildPath(here, "auto_patch.py")
If Not fso.FileExists(script) Then script = fso.BuildPath(fso.BuildPath(here, "work"), "auto_patch.py")

pyw = ""
If WScript.Arguments.Count >= 2 Then pyw = WScript.Arguments(1)
If pyw = "" Or Not fso.FileExists(pyw) Then pyw = FindPython()

intervalMs = 600000   ' 10 分钟
bootDelayMs = 20000   ' 开机延迟 20 秒

Function LogLine(msg)
    On Error Resume Next
    Dim fp
    Set fp = fso.OpenTextFile(logPath, 8, True)
    fp.WriteLine "[" & Now & "] " & msg
    fp.Close
End Function

Function FindPython()
    Dim envPath, local, baseDir, folder, exe
    On Error Resume Next
    envPath = shell.ExpandEnvironmentStrings("%ZALOPC_PYTHON%")
    If envPath <> "" And fso.FileExists(envPath) Then
        FindPython = envPath
        Exit Function
    End If
    local = shell.ExpandEnvironmentStrings("%LOCALAPPDATA%")
    baseDir = fso.BuildPath(local, "Programs\Python")
    If fso.FolderExists(baseDir) Then
        For Each folder In fso.GetFolder(baseDir).SubFolders
            exe = fso.BuildPath(folder.Path, "pythonw.exe")
            If fso.FileExists(exe) Then
                FindPython = exe
                Exit Function
            End If
        Next
    End If
    exe = CommandPath("pythonw.exe")
    If exe <> "" Then
        FindPython = exe
        Exit Function
    End If
    exe = CommandPath("python.exe")
    If exe <> "" Then FindPython = exe
End Function

Function CommandPath(name)
    On Error Resume Next
    Dim proc, result
    Set proc = shell.Exec("cmd /c for %i in (" & name & ") do @echo %~$PATH:i")
    result = Trim(proc.StdOut.ReadAll())
    If InStr(result, "%PATH%") > 0 Then result = ""
    CommandPath = result
End Function

If pyw = "" Then
    LogLine "ERROR: 找不到 pythonw.exe/python.exe，守护未启动"
    WScript.Quit 1
End If
If Not fso.FileExists(script) Then
    LogLine "ERROR: 找不到 auto_patch.py：" & script
    WScript.Quit 1
End If

LogLine "守护启动 python=" & pyw & " script=" & script
WScript.Sleep bootDelayMs

Do
    LogLine "watchdog tick -> auto_patch.py"
    On Error Resume Next
    ' 0=隐藏窗口, True=等待完成，避免并发跑多条流水线
    shell.Run """" & pyw & """ """ & script & """", 0, True
    If Err.Number <> 0 Then
        LogLine "ERROR running auto_patch: " & Err.Description
        Err.Clear
    End If
    On Error GoTo 0
    WScript.Sleep intervalMs
Loop
