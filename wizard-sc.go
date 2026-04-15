package main

import (
	"flag"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ScanJob struct {
	host string
	port int
}

type ScanResult struct {
	host string
	port int
	open bool
}

func handlerFlag() (string, int, []int, int, error) {
	var target string
	var timeOut int
	var portsInput string
	var concurrency int

	flag.StringVar(&target, "a", "", "target host or CIDR (e.g., 192.168.1.1 or 192.168.1.0/24)")
	flag.IntVar(&timeOut, "t", 3, "timeout in seconds")
	flag.StringVar(&portsInput, "p", "1-1024", "ports (example: 20-40 or 90,22 or 20-40,90,22)")
	flag.IntVar(&concurrency, "c", 50, "number of concurrent workers (default 50)")

	flag.Parse()

	if target == "" {
		return "", 0, nil, 0, fmt.Errorf("Target not declared (-a)")
	}

	portsList, err := parsePorts(portsInput)
	if err != nil {
		return "", 0, nil, 0, err
	}

	return target, timeOut, portsList, concurrency, nil
}

func parsePorts(portsInput string) ([]int, error) {
	var ports []int
	parts := strings.Split(portsInput, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("Invalid port range: %s", part)
			}
			start, err := strconv.Atoi(rangeParts[0])
			if err != nil {
				return nil, fmt.Errorf("Invalid port number: %s", rangeParts[0])
			}
			end, err := strconv.Atoi(rangeParts[1])
			if err != nil {
				return nil, fmt.Errorf("Invalid port number: %s", rangeParts[1])
			}
			if start > end {
				return nil, fmt.Errorf("Invalid range: %d > %d", start, end)
			}
			for port := start; port <= end; port++ {
				if port < 1 || port > 65535 {
					return nil, fmt.Errorf("Port out of range: %d", port)
				}
				ports = append(ports, port)
			}
		} else {
			port, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("Invalid port number: %s", part)
			}
			if port < 1 || port > 65535 {
				return nil, fmt.Errorf("Port out of range: %d", port)
			}
			ports = append(ports, port)
		}
	}

	seen := make(map[int]bool)
	unique := []int{}
	for _, port := range ports {
		if !seen[port] {
			seen[port] = true
			unique = append(unique, port)
		}
	}

	return unique, nil
}

func hostsFromCIDR(cidr string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}
	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); incIP(ip) {
		ips = append(ips, ip.String())
	}
	if len(ips) > 2 {
		ips = ips[1 : len(ips)-1]
	}
	return ips, nil
}

func incIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func scanPort(host string, port int, timeout int) bool {
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, time.Duration(timeout)*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func scanHost(host string, ports []int, timeout int, workers int, results chan<- ScanResult, wg *sync.WaitGroup) {
	defer wg.Done()

	var hostWg sync.WaitGroup
	portJobs := make(chan int, len(ports))

	for i := 0; i < workers; i++ {
		hostWg.Add(1)
		go func() {
			defer hostWg.Done()
			for port := range portJobs {
				open := scanPort(host, port, timeout)
				results <- ScanResult{host: host, port: port, open: open}
			}
		}()
	}

	for _, port := range ports {
		portJobs <- port
	}
	close(portJobs)

	hostWg.Wait()
}

const (
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Bold   = "\033[1m"
	Reset  = "\033[0m"
)

func printPanel() {
	fmt.Printf("\n")
	fmt.Printf("%v%v          _                  _     %v (\\.   \\      ,/)%v\n", Bold, Red, Blue, Reset)
	fmt.Printf("%v%v         (_)                | |     %v \\(   |\\     )/%v\n", Bold, Red, Blue, Reset)
	fmt.Printf("%v%v__      ___ ______ _ _ __ __| |     %v //\\  | \\   /\\\\%v\n", Bold, Red, Blue, Reset)
	fmt.Printf("%v%v\\ \\ /\\ / / |_  / _` | '__/ _` |  %v   (/ /\\_#oo#_/\\ \\)%v\n", Bold, Red, Blue, Reset)
	fmt.Printf("%v%v \\ V  V /| |/ / (_| | | | (_| |     %v \\/\\  ####  /\\/%v\n", Bold, Red, Blue, Reset)
	fmt.Printf("%v%v  \\_/\\_/ |_/___\\__,_|_|  \\__,_| %v          `##'%v\n", Bold, Red, Blue, Reset)
	fmt.Printf("%v%v======================================================%v\n", Bold, Green, Reset)
	fmt.Printf("%v%v|-> Coded By :%v 0xdy%v\n", Bold, Blue, Yellow, Reset)
	fmt.Printf("%v%v======================================================%v\n\n", Bold, Green, Reset)
}

func runCode() {
	printPanel()
	target, timeout, portsList, concurrency, err := handlerFlag()
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(portsList) == 0 {
		fmt.Println("No ports to scan!")
		return
	}

	var hosts []string
	if strings.Contains(target, "/") {
		hosts, err = hostsFromCIDR(target)
		if err != nil {
			fmt.Printf("Invalid CIDR: %v\n", err)
			return
		}
		fmt.Printf("%v[+] Scanning network: %s (%d hosts)%v\n", Yellow, target, len(hosts), Reset)
	} else {
		hosts = []string{target}
		fmt.Printf("%v[+] Scanning host: %s%v\n", Yellow, target, Reset)
	}

	fmt.Printf("%v[+] Total ports to scan per host: %d%v\n", Yellow, len(portsList), Reset)
	fmt.Printf("%v[+] Timeout: %d seconds%v\n", Yellow, timeout, Reset)
	fmt.Printf("%v[+] Concurrency: %d workers%v\n\n", Yellow, concurrency, Reset)

	start := time.Now()

	results := make(chan ScanResult, 5000)
	var scanWg sync.WaitGroup

	maxConcurrentHosts := 30
	hostSem := make(chan struct{}, maxConcurrentHosts)

	for _, host := range hosts {
		scanWg.Add(1)
		hostSem <- struct{}{}
		go func(h string) {
			defer func() { <-hostSem }()
			scanHost(h, portsList, timeout, concurrency, results, &scanWg)
		}(host)
	}

	go func() {
		scanWg.Wait()
		close(results)
	}()

	openCount := 0
	resultsMap := make(map[string][]int)

	for res := range results {
		if res.open {
			openCount++
			resultsMap[res.host] = append(resultsMap[res.host], res.port)
			fmt.Printf("%v[+] %s : Port %d OPEN%v\n", Green, res.host, res.port, Reset)
		}
	}

	fmt.Printf("\n%v==================== SUMMARY ====================%v\n", Bold, Reset)
	for host, ports := range resultsMap {
		fmt.Printf("%v%v : %v open ports -> %v%v\n", Blue, host, len(ports), ports, Reset)
	}
	fmt.Printf("%vTotal open ports found: %d%v\n", Green, openCount, Reset)
	fmt.Printf("%vTotal time: %v%v\n", Green, time.Since(start), Reset)
}

func main() {
	runCode()
}
