#requires -Version 7
$ErrorActionPreference='Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
if(Test-Path .runtime/quay.db){throw 'Use a fresh release copy for the launcher check'}
function Invoke-Quay([string]$route,[hashtable]$payload){
    Invoke-RestMethod "http://127.0.0.1:8791/$route" -Method Post -Headers @{'X-Synthetic-Role'='importer'} -ContentType 'application/json' -Body ($payload|ConvertTo-Json -Depth 7 -Compress)
}
foreach ($phase in 'save','read'){
    $shell=Start-Process -FilePath $env:ComSpec -ArgumentList '/d /c run.bat' -WindowStyle Hidden -PassThru -RedirectStandardOutput ".runtime/$phase.out" -RedirectStandardError ".runtime/$phase.log"
    $child=$null
    try {
        $until=[datetime]::UtcNow.AddSeconds(90)
        do {
            Start-Sleep -Milliseconds 400
            if ($shell.HasExited -or [datetime]::UtcNow -gt $until){throw 'Launcher unavailable. Check port 8791.'}
            $child=Get-CimInstance Win32_Process -Filter "ParentProcessId=$($shell.Id) AND Name='quay.exe'" |
                Where-Object {$_.ExecutablePath -eq (Resolve-Path '.runtime/quay.exe').Path}
        } until ($child -and (Select-String -Path ".runtime/$phase.out" -SimpleMatch 'http://127.0.0.1:8791' -Quiet))
        if ($phase -eq 'save'){
            Invoke-Quay act @{Op='open';ID='LC-1';Amount=4050;Quantity=100;Token='save-test'} | Out-Null
        }
        $list=Invoke-Quay history @{}
        if ($list.Count -ne 1 -or $list[0].Phase -ne 'Requested'){throw 'Missing persisted trade'}
        Write-Output "PASS run.bat $phase and persisted trade"
    } finally {
        if ($child -and !$shell.HasExited) {
            $running=Get-CimInstance Win32_Process -Filter "ProcessId=$($child.ProcessId)"
            if ($running.ParentProcessId -eq $shell.Id -and $running.CreationDate -eq $child.CreationDate){
                Stop-Process -Id $child.ProcessId
            }
        }
        if (!$shell.WaitForExit(5000)){Stop-Process -Id $shell.Id}
    }
}
