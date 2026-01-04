package main

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
	"net"
	"log"
)

type Entry struct {
	data   string
	expiry int64
}

var store = make(map[string]Entry)


var Handler = map[string]func([]string, net.Conn) [][]byte {
	"PING":     handlePing,
	"ECHO":     handleEcho,
	"GET":      handleGet,
	"SET":      handleSet,
	"INFO":     handleInfo,
	"REPLCONF": handleReplConf,
	"PSYNC":    handlePsync,
}

func propagateToReplicas(data []string) {
	respString := arrayToRESPString(data)
	for _, replica := range Metadata.Replicas {
		go replica.Write(respString)
	}
}

func handlePing(arguments []string, conn net.Conn) [][]byte {
	return [][]byte{[]byte("+PONG\r\n")}
}

func handleEcho(arguments []string, conn net.Conn) [][]byte {
	return [][]byte{[]byte("+" + arguments[1] + "\r\n")}
}

func handleGet(arguments []string, conn net.Conn) [][]byte {
	value, ok := store[arguments[1]]
	if !ok {
		return [][]byte{[]byte("$-1\r\n")}
	}

	if value.expiry != -1 && value.expiry < time.Now().UnixMilli() {
		delete(store, arguments[1])
		return [][]byte{[]byte("$-1\r\n")}
	}

	return [][]byte{[]byte("$" + fmt.Sprint(len(value.data)) + "\r\n" + value.data + "\r\n")}
}

func handleSet(arguments []string, conn net.Conn) [][]byte {
	var expiry int64
	expiry = -1
	if len(arguments) > 3 && strings.ToUpper(arguments[3]) == "PX" {
		i, err := strconv.Atoi(arguments[4])
		expiry = int64(i) + time.Now().UnixMilli()
		if err != nil {
			return [][]byte{[]byte("-ERR invalid expiry\r\n")}
		}
	}
	store[arguments[1]] = Entry{data: arguments[2], expiry: expiry}
	log.Println("Propagating to replicas with arguments:", arguments)

	propagateToReplicas(arguments)
	if Metadata.ReplicaOf != nil {
		return [][]byte{}
	}
	return [][]byte{[]byte("+OK\r\n")}
}

func handleInfo(arguments []string, conn net.Conn) [][]byte {
	var builder strings.Builder

	role := "role:master"
	if Metadata.ReplicaOf != nil {
		role = "role:slave"
	}
	builder.WriteString(role + "\n")
	builder.WriteString("master_replid:" + Metadata.MasterReplId + "\n")
	builder.WriteString(fmt.Sprintf("master_repl_offset:%d", Metadata.MasterReplOffset))
	builder.WriteString("\r\n")

	result := builder.String()
	result = fmt.Sprintf("$%d\r\n%s", len(result)-2, result)
	return [][]byte{[]byte(result)}
}

func handleReplConf(arguments []string, conn net.Conn) [][]byte {
    // Handle "REPLCONF GETACK *" by returning the current replication offset
    if len(arguments) >= 2 && strings.ToUpper(arguments[1]) == "GETACK" {
        // Format response as: *3\r\n$8\r\nREPLCONF\r\n$3\r\nACK\r\n$<len>\r\n<offset>\r\n
        return [][]byte{[]byte("*3\r\n$8\r\nREPLCONF\r\n$3\r\nACK\r\n$1\r\n0\r\n")}
    }
    // Default response for other REPLCONF subcommands
    return [][]byte{[]byte("+OK\r\n")}
}

func handlePsync(arguments []string, conn net.Conn) [][]byte {
	Metadata.Replicas = append(Metadata.Replicas, conn)
	var emptyRDB, _ = hex.DecodeString("524544495330303131fa0972656469732d76657205372e322e30fa0a72656469732d62697473c040fa056374696d65c26d08bc65fa08757365642d6d656dc2b0c41000fa08616f662d62617365c000fff06e3bfec0ff5aa2")

	return [][]byte{
		[]byte("+FULLRESYNC " + Metadata.MasterReplId + " 0\r\n"),
		[]byte(fmt.Sprintf("$%d\r\n%s", len(emptyRDB), emptyRDB)),
	}
}
