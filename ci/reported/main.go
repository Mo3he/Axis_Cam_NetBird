// Command reported prints what NetBird tells its server about this device: the
// NetBird version, the OS name and the OS version. The Dockerfile runs it with
// the flags of the real build, so a wrong text stops the build.
package main

import (
	"context"
	"fmt"

	"github.com/netbirdio/netbird/client/system"
)

func main() {
	info := system.GetInfo(context.Background())
	fmt.Printf("%s|%s|%s\n", info.NetbirdVersion, info.OS, info.OSVersion)
}
