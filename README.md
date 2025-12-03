# IP-Addr-Counter
## Code name "ips"

### Counts unique IPs 
This tool counts all unique IP addresses in a provided file and displays a total number of them. Only IPv4 addresses are counted. IPv6 are ignored as per requirement only files with IPv4 provided. Also run time and total number of scanned IPs would be displayed as a bonus.

## Usage:
*go run ips test.txt*

or

*go test -v*

## Notes:
Tested on a huge file with **8000000000** IPs which is **120Gb** approximately on a disk. Result of the test is provided below:

- **Total unique count:**  1000000000

- **Total parsed:**  8000000000

- **Time elapsed:**  5m22.2015838s