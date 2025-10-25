package main

import (
	"fmt"
	"log"
	"os"

	git "github.com/go-git/go-git/v6"
	gitssh "github.com/go-git/go-git/v6/plumbing/transport/ssh"
	"golang.org/x/crypto/ssh"
)

func main() {
	repoPath := "/Volumes/Elements/code/gittest" // 本地仓库路径

	// 打开仓库
	r, err := git.PlainOpen(repoPath)
	if err != nil {
		log.Fatal(err)
	}

	// 加载 SSH 私钥
	sshKeyPath := os.Getenv("HOME") + "/.ssh/id_rsa"
	publicKeys, err := gitssh.NewPublicKeysFromFile("xiecui", sshKeyPath, "")
	if err != nil {
		log.Fatal(err)
	}

	// 忽略 host key 检查（测试用，生产建议用 known_hosts）
	publicKeys.HostKeyCallback = ssh.InsecureIgnoreHostKey()

	// 执行 push
	err = r.Push(&git.PushOptions{
		RemoteName: "origin",
		Auth:       publicKeys,
		Progress:   os.Stdout,
	})
	if err != nil {
		if err == git.NoErrAlreadyUpToDate {
			fmt.Println("已经是最新的。")
		} else {
			log.Fatal(err)
		}
	} else {
		fmt.Println("Push 成功！")
	}
}
