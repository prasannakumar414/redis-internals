package main

import (
	"fmt"
	"io"
	"log"
	"net"

	"github.com/prasannakumar414/redis_server/core"
)

type Server struct {
	config            *Config
	concurrentClients int
}

func NewServer(c *Config) *Server {
	return &Server{
		config:            c,
		concurrentClients: 0,
	}
}

// Starts Running a Synchronous TCP server at configured port.
func (s *Server) RunSyncTCPServer() {
	// start listening to configured host and port
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", s.config.Host, s.config.Port))
	if err != nil {
		panic(err)
	}
	fmt.Printf("Listening at %s:%d\n", s.config.Host, s.config.Port)
	// an infinite loop to listen over tcp connection
	for {
		// blocking call accepts one client at a time
		c, err := listener.Accept()
		if err != nil {
			panic(err)
		}
		s.concurrentClients += 1
		log.Println("Accecpted client with address", c.RemoteAddr().String())
		log.Println("Current Clients : ", s.concurrentClients)

		for {
			// listen over socket, read and return commmands continuosly until a error or client disconnects.
			// readCommand uses conn.Read which is a blocking call that waits until a signal is sent from the client.
			cmd, args, err := readCommand(c)
			if err != nil {
				c.Close()
				s.concurrentClients -= 1
				log.Println("Client disconnected", c.RemoteAddr())
				log.Println("Current Clients : ", s.concurrentClients)
				if err == io.EOF {
					break
				}
				log.Println(err)
			}
			log.Println("Message sent by client is", cmd)
			response, err := evaluateCommand(cmd, args)
			err = respondToCommand(c, []byte(response))
			if err != nil {
				log.Println("error when sending response")
			}
		}
	}
}

func readCommand(c net.Conn) (string, []byte, error) {
	// max size to read in one shot 512 bytes
	var buf []byte = make([]byte, 512)
	n, err := c.Read(buf[:])
	if err != nil {
		return "", nil, err
	}
	log.Println("message size", n)
	log.Println("message is", string(buf[:n]))
	value, delta, err := core.DecodeOne(buf[:n])
	if err != nil {
		return "", nil, err
	}
	log.Println("delta is", delta)
	return value.(string), buf[delta:n], nil
}

func evaluateCommand(cmd string, args []byte) (string, error) {
	switch cmd {
	case "PING":
		return "PONG", nil
	default:
		return "PONG", nil
	}
}

func respondToCommand(c net.Conn, response []byte) error {
	if _, err := c.Write(response); err != nil {
		return err
	}
	return nil
}
