Write-Host "Starting nodes..."
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run node/main.go node1"
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run node/main.go node2"
Start-Process -NoNewWindow -FilePath "go" -ArgumentList "run node/main.go node3"

# Keep PowerShell open to view logs
Read-Host "Press Enter to exit and stop all nodes"
Stop-Process -Name "go"