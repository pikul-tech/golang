$client = [System.Net.Sockets.TcpClient]::new("127.0.0.1", 4001)
$stream = $client.GetStream()

$writer = [System.IO.StreamWriter]::new($stream)
$writer.AutoFlush = $true

$reader = [System.IO.StreamReader]::new($stream)

$writer.WriteLine("SI")
$reader.ReadLine()

$client.Close()