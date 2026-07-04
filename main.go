package main

import "github.com/cod3ddy/gynx/cmd"

var version = "dev"

func main() {
	cmd.SetVersion(version)
	cmd.Execute()
}
