package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type User struct {
	Browsers []string `json:"browsers"`
	Email    string   `json:"email"`
	Name     string   `json:"name"`
}

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {
	/*
		!!! !!! !!!
		обратите внимание - в задании обязательно нужен отчет
		делать его лучше в самом начале, когда вы видите уже узкие места, но еще не оптимизировалм их
		так же обратите внимание на команду в параметром -http
		перечитайте еще раз задание
		!!! !!! !!!
	*/
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	seenBrowsers := make(map[string]bool)
	foundUsers := strings.Builder{}
	uniqueBrowsers := 0

	i := -1
	user := new(User)
	for scanner.Scan() {
		i++
		lineBytes := scanner.Bytes()
		err := json.Unmarshal(lineBytes, user)
		if err != nil {
			panic(err)
		}

		var isAndroid, isMSIE bool
		for _, browser := range user.Browsers {
			hasAndroid := strings.Contains(browser, "Android")
			hasMSIE := strings.Contains(browser, "MSIE")

			if hasAndroid {
				isAndroid = true
			}

			if hasMSIE {
				isMSIE = true
			}

			if !(hasAndroid || hasMSIE) {
				continue
			}

			if !seenBrowsers[browser] {
				seenBrowsers[browser] = true
				uniqueBrowsers++
			}
		}

		if !(isAndroid && isMSIE) {
			continue
		}

		// log.Println("Android and MSIE user:", user["Name"], user["Email"])
		email := strings.ReplaceAll(user.Email, "@", " [at] ")
		foundUsers.WriteString(fmt.Sprintf("[%d] %s <%s>\n", i, user.Name, email))
	}

	fmt.Fprintln(out, "found users:\n"+foundUsers.String())
	fmt.Fprintln(out, "Total unique browsers", len(seenBrowsers))
}
