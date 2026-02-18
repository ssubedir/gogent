$BinaryName = "gogent"
$DistDir = "dist"
$CmdDir = "cmd/gogent"

if (Test-Path $DistDir) {
    Remove-Item -Recurse -Force $DistDir
}

New-Item -ItemType Directory -Path $DistDir | Out-Null

go build -o "$DistDir/$BinaryName.exe" "./$CmdDir"

Copy-Item ".gogent.yaml" "$DistDir/.gogent.yaml"
Copy-Item "mcp.json" "$DistDir/mcp.json"
Copy-Item -Recurse "skills" "$DistDir/skills"

Write-Host "Build complete. Output in $DistDir/"
