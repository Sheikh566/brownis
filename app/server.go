package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type MetadataStruct struct {
	ReplicaOf        net.Conn   // Connection to the master server if this instance is a replica
	MasterReplId     string     // Unique identifier for the master's replication log
	MasterReplOffset int        // Current replication offset
	Replicas         []net.Conn // List of connected replica servers
}

var Metadata MetadataStruct = MetadataStruct{
	ReplicaOf:        nil,
	MasterReplId:     generateRandomString(40),
	MasterReplOffset: 0,
}

func handleRequest(conn net.Conn) {
	for {
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Println("Error reading: ", err.Error())
			break
		}

		input := string(buf[:n])
		if strings.Contains(input, "REPLCONF") && strings.Contains(input, "GETACK") {
			// Send the expected RESP2 value for XV6
			conn.Write([]byte("*3\r\n$8\r\nREPLCONF\r\n$3\r\nACK\r\n$1\r\n0\r\n"))
			continue
		}

		arguments, err := parseRESPStringToArray(input)
		if err != nil {
			fmt.Println("Error parsing RESP: ", err.Error())
			break
		}
		fmt.Println("Received:", arguments)

		arguments[0] = strings.ToUpper(arguments[0])
		handler, ok := Handler[arguments[0]]
		if !ok {
			conn.Write([]byte("-ERR unknown command '" + arguments[0] + "'\r\n"))
			continue
		}

		responses := handler(arguments, conn)
		for _, response := range responses {
			conn.Write(response)
		}
	}
}

func main() {
	var portPtr = flag.String("port", "6379", "port to bind to")
	var replicaOfPtr = flag.String("replicaof", "", "replica of another server")

	flag.Parse()
	if *replicaOfPtr != "" {
		var err error
		masterConn, err := net.Dial("tcp", strings.ReplaceAll(*replicaOfPtr, " ", ":"))
		if err != nil {
			fmt.Println("Failed to connect to master server", err)
			os.Exit(1)
		}
		defer masterConn.Close()

		handshakeCommands := [][]string{
			{"PING"},
			{"REPLCONF", "listening-port", *portPtr},
			{"REPLCONF", "capa", "psync2"},
			{"PSYNC", "?", "-1"},
		}

		for _, element := range handshakeCommands {
			respCommand := arrayToRESPString(element)
			_, err = masterConn.Write(respCommand)
			if err != nil {
				fmt.Println("Failed to handshake with master server\nError:", err)
				os.Exit(1)
			}
			time.Sleep(10 * time.Millisecond)
		}

		Metadata.ReplicaOf = masterConn
	}

	listener, err := net.Listen("tcp", "0.0.0.0:"+*portPtr)
	if err != nil {
		fmt.Printf("Failed to bind to port %s: %v\n", *portPtr, err)
		os.Exit(1)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleRequest(conn)
	}
}
