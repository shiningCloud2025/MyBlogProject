[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-ChildItem -LiteralPath 'C:\Users\Administrator\GolandProjects\MyBlogProject' -Recurse | Where-Object { $_.FullName -notmatch '\\docs\\' -and $_.FullName -notmatch '\\.idea\\' } | Select-Object FullName
