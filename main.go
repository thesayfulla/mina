package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("bro wat..")
	}
}

func run() {
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID,
	}

	must(cmd.Run())
}

func child() {
	fmt.Printf("running %v as PID %d\n", os.Args[2:], os.Getpid())
	
	must(syscall.Sethostname([]byte("container")))

	// resource limits for container
	must(syscall.Setrlimit(syscall.RLIMIT_AS, &syscall.Rlimit{
		Cur: 128 * 1024 * 1024, // 128 MB memory
		Max: 128 * 1024 * 1024,
	}))

	// process/threads for container
	must(syscall.Setrlimit(syscall.RLIMIT_NPROC, &syscall.Rlimit{
		Cur: 64,
		Max: 64,
	}))

	// cpu time
	must(syscall.Setrlimit(syscall.RLIMIT_CPU, &syscall.Rlimit{
		Cur: 10, // 10 seconds CPU time
		Max: 10,
	}))

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	must(syscall.Chroot("./rootfs"))
	must(os.Chdir("/"))
	must(syscall.Mount("proc", "proc", "proc", 0, ""))

	must(cmd.Run())
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
