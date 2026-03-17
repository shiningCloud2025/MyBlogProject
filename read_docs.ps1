[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$docsPath = 'C:\Users\Administrator\GolandProjects\MyBlogProject\docs'
$items = Get-ChildItem -LiteralPath $docsPath -Recurse
foreach ($item in $items) {
    Write-Output $item.FullName
}
