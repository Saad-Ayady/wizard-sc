# 🚀 wizard scaner

<p align="center">
  <img src="https://cdn.pfps.gg/pfps/9126-wizard.png" width="300"/>
</p>

Fast & Concurrent TCP Port Scanner written in Go

---

## 👨‍💻 Author

**0xdy**

* Web & API Red Team Security Specialist
* Bug Bounty Hunter
* Full Stack Software Engineer

---

## 📌 Description

wizard-sc is a high-performance TCP port scanner built in Go, designed for speed, scalability, and flexibility. It leverages goroutines and worker pools to scan thousands of ports efficiently.

This tool is ideal for:

* Reconnaissance (Recon)
* Bug Bounty hunting
* Red Team operations
* Network auditing

---

## ⚡ Features

* 🔥 High-speed concurrent port scanning
* 🎯 Customizable concurrency (workers)
* 🌐 Support for single hosts and CIDR ranges
* 🧠 Efficient worker pool architecture
* ⏱ Adjustable timeout handling
* 📊 Clean and structured output
* 🎨 Colored CLI interface
* 🧹 Automatic duplicate port removal

---

## 🛠 Installation

```bash
git clone <your-repo>
cd wizard-sc
go run wizard-sc.go
```
> or u can use golang installer
```bash
go install github.com/Saad-Ayady/wizard-sc@latest
export PATH=$PATH:$HOME/go/bin
source ~/.zshrc
```

---

## 🚀 Usage

```bash
go run wizard-sc.go -a <target> -p <ports> -t <timeout> -c <concurrency>
```

---

## ⚙️ Flags

| Flag | Description                  | Default  |
| ---- | ---------------------------- | -------- |
| `-a` | Target host or CIDR          | required |
| `-p` | Ports (range or list)        | 1-1024   |
| `-t` | Timeout (seconds)            | 3        |
| `-c` | Number of concurrent workers | 50       |

---

## 🧪 Examples

### Scan single host

```bash
go run wizard-sc.go -a scanme.nmap.org
```

### Scan specific ports

```bash
go run wizard-sc.go -a scanme.nmap.org -p 22,80,443
```

### Scan port range

```bash
go run wizard-sc.go -a scanme.nmap.org -p 1-2000
```

### High-speed scan

```bash
go run wizard-sc.go -a scanme.nmap.org -p 1-5000 -c 500 -t 2
```

### Scan CIDR network

```bash
go run wizard-sc.go -a 192.168.1.0/24 -p 1-1000 -c 200
```

---

## 🧠 How It Works

* Parses input flags (target, ports, timeout, concurrency)
* Expands CIDR ranges into individual hosts
* Uses worker pools to scan ports concurrently
* Each worker performs TCP connection attempts using timeouts
* Collects results asynchronously and prints open ports

---

## 📈 Performance

* Scans thousands of ports in seconds
* Linear scalability with port ranges
* Optimized for speed over deep analysis

---

## 💡 Future Improvements

* Banner grabbing
* Service detection
* SYN scan support (raw sockets)
* Rate limiting
* Retry mechanism
* Distributed scanning

---

## ⭐ Contributing

Feel free to fork, improve, and submit pull requests.

---

## 🧨 Final Words

wizard-sc is not just a learning project — it's a solid foundation for building advanced offensive security tools.

Keep hacking. 🚀
