package mazeconnect

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

const (
	timeoutSec = 8.0
	numRetries = 2 // not really necessary with TCP
	ackString  = "acknowledged\n"
)

var serverAddr = "192.168.88.225:2390" // TODO: make this dynamic
var serverAddrOverride = false

func (mc *MazeConnection) SetAddr(newaddr string) (err error) {
	serverAddr = newaddr
	serverAddrOverride = true
	err = nil
	return
}

// connect to maze simulator
func (mc *MazeConnection) hw_init() (err error) {

	// try to get robot ip address from local file
	// TODO: make this an acutal configuration file (YAML, JSON, or similar)
	if !serverAddrOverride {
		file, err := os.Open("/etc/engg415-robot-ip.txt")
		if err != nil {
			log.Println("Couldn't open IP address file... using default.")
		} else {
			scanner := bufio.NewScanner(file)
			scanner.Split(bufio.ScanLines)
			scanner.Scan()
			serverAddr = scanner.Text()
			log.Println("Read server address from file: ", serverAddr)
		}
	}

	socketconn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		return
	}
	mc.socketconn = socketconn

	return
}

// step forward
func (mc *MazeConnection) hw_stepforward() (err error) {

	var readstr string
	c := make(chan string)
	go func() {
		mystr, thiserr := bufio.NewReader(mc.socketconn).ReadString('\n')
		err = thiserr
		c <- mystr
	}()

	for range numRetries {

		_, err = mc.socketconn.Write([]byte("df"))
		if err != nil {
			return
		}

		select {
		case readstr = <-c:
			if readstr != ackString {
				err = fmt.Errorf("Incorrect reply received: %v", readstr)
			}

			// success... delay if requested
			time.Sleep(mc.hwdelay)
			return nil
		case <-time.After(timeoutSec * time.Second):
			err = errors.New("hw_stepforward() timeout")
		}
		log.Println("Timeout.")
	}

	return
}

func (mc *MazeConnection) hw_observewalls() (wallstate []int, err error) {
	wallstate = make([]int, 4)

	c := make(chan string)
	var data string
	go func() {
		mystr, thiserr := bufio.NewReader(mc.socketconn).ReadString('\n')
		err = thiserr
		c <- mystr
	}()

	for range numRetries {

		_, err = mc.socketconn.Write([]byte("sw"))
		if err != nil {
			return
		}

		select {
		case data = <-c:
			if len(data) != 5 {

				err = fmt.Errorf("agent returned string of wrong length (%v): '%v'", len(data), data)
				return
			}
			for i := 0; i < 4; i++ {
				if data[i] == '1' {
					wallstate[i] = 1
				} else {
					wallstate[i] = 0
				}
			}
			err = nil

			// success... delay if requested
			time.Sleep(mc.hwdelay)
			return
		case <-time.After(6 * time.Second):
			err = errors.New("hw_observewalls() timeout")
		}
		log.Println("Timeout.")
	}

	err = errors.New("timeout sensing walls")
	return
}

func (mc *MazeConnection) hw_turnleft() (err error) {

	var readstr string
	c := make(chan string)
	go func() {
		mystr, thiserr := bufio.NewReader(mc.socketconn).ReadString('\n')
		err = thiserr
		c <- mystr
	}()

	for range 3 {
		_, err = mc.socketconn.Write([]byte("tl"))
		if err != nil {
			return
		}

		select {
		case readstr = <-c:
			if readstr != ackString {
				err = fmt.Errorf("Incorrect reply received: %v", readstr)
			}

			// success... delay if requested
			time.Sleep(mc.hwdelay)
			return nil
		case <-time.After(timeoutSec * time.Second):
			err = errors.New("hw_turnleft() timeout")
		}
		log.Println("Timeout.")
	}

	return
}

func (mc *MazeConnection) hw_turnright() (err error) {

	var readstr string
	c := make(chan string)
	go func() {
		mystr, thiserr := bufio.NewReader(mc.socketconn).ReadString('\n')
		err = thiserr
		c <- mystr
	}()

	for range numRetries {
		_, err = mc.socketconn.Write([]byte("tr"))
		if err != nil {
			return
		}

		select {
		case readstr = <-c:
			if readstr != ackString {
				err = fmt.Errorf("Incorrect reply received: %v", readstr)
			}

			// success... delay if requested
			time.Sleep(mc.hwdelay)
			return nil
		case <-time.After(timeoutSec * time.Second):
			err = errors.New("hw_turnright() timeout")
		}
		log.Println("Timeout.")
	}

	return
}

func (mc *MazeConnection) hw_retrievedebugdata() (debugstr string, err error) {
	err = nil

	_, err = mc.socketconn.Write([]byte("debug"))
	if err != nil {
		return
	}

	c := make(chan string)
	go func() {
		mystr, thiserr := bufio.NewReader(mc.socketconn).ReadString('\n')
		err = thiserr
		c <- mystr
	}()
	select {
	case debugstr = <-c:
	case <-time.After(timeoutSec * time.Second):
		err = errors.New("hw_retrivedebugdata() timeout")
		return
	}

	// no delay for returning debug data
	return
}
