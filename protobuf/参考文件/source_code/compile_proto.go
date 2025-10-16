package main

import (
	"io"
	"log"
	"regexp"
	"sort"
	"strconv"

	"os"

	"fmt"

	"path"

	"bytes"

	"bufio"

	"strings"

	"os/exec"

	"io/ioutil"

	"path/filepath"

	"github.com/eiannone/keyboard"
)

// 源文件所在文件夹路径
var protoFileDirPath string

// 生成加密文件路径列表
var compileFileDirPathList []string

// 生成的bytes文件名字
var bytesFileName = "all.bytes"

// message_define.lua文件
var messageDefineFileName = "message_define.bytes"

//proto文件扩展名
var protoExtName = ".proto"

//当前工具所在目录
var toolPath = ""

func main() {
	if !setFilePaths() {
		pause()
		return
	}

	// 全部proto文件路径
	protoFilesPath := getAllFilePath(protoFileDirPath, ".proto")

	toolPath, _ = os.Getwd()
	for _, protoFilePath := range protoFilesPath {
		copy(protoFilePath, toolPath+"/"+path.Base(protoFilePath))
	}

	cmdName := "protoc.bat"
	cmd := exec.Command(cmdName)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		fmt.Println("exec the cmd ", cmdName, " failed")
		return
	}
	// 普通日志
	logScan := bufio.NewScanner(stdout)
	for logScan.Scan() {
		text := logScan.Text()
		if strings.Index(text, "compile") >= 0 {
			if strings.Index(text, ":\\") >= 0 {
				text = path.Base(strings.ReplaceAll(text, "compile ", ""))
				strList := strings.Split(text, "\\")
				fileName := strList[len(strList)-1]
				for _, protoFilePath := range protoFilesPath {
					if strings.Index(protoFilePath, fileName) >= 0 {
						text = "compile " + protoFilePath
						break
					}
				}
				fmt.Println(text)
			} else {
				fmt.Println(text)
			}
		}
	}

	isError := false

	// 错误日志
	scan := bufio.NewScanner(stderr)
	for scan.Scan() {
		errText := scan.Text()
		if errText != "" {
			isError = true
		}
		fmt.Println(errText)
	}

	// 等待命令执行完
	cmd.Wait()

	if !isError {

		for _, createFileFirPath := range compileFileDirPathList {
			allBytesError := copy(toolPath+"/"+bytesFileName, createFileFirPath+"/"+bytesFileName)
			msgDefinePath := createFileFirPath + "/" + messageDefineFileName
			createMessageDefineFile(msgDefinePath)
			if allBytesError != nil {
				fmt.Println(allBytesError)
			}
		}
	}

	deleteAllProtoAndPbFile()

	pause()
}

// 参考此方法打印bat内容
// func Exec(name string) {
// 	cmd := exec.Command(name)
// 	stderr, _ := cmd.StderrPipe()
// 	stdout, _ := cmd.StdoutPipe()
// 	if err := cmd.Start(); err != nil {
// 		fmt.Println("exec the cmd ", name, " failed", err)
// 		return
// 	}

// 	// 正常日志
// 	logScan := bufio.NewScanner(stdout)
// 	for logScan.Scan() {
// 		text := logScan.Text()
// 		if strings.Index(text, "compile") >= 0 {
// 			fmt.Println(text)
// 		}
// 	}
// 	// 错误日志
// 	scan := bufio.NewScanner(stderr)
// 	for scan.Scan() {
// 		fmt.Println(scan.Text())
// 	}
// 	// 等待命令执行完
// 	cmd.Wait()
// 	if !cmd.ProcessState.Success() {
// 		// 执行失败，返回错误信息
// 		fmt.Println("执行失败")
// 	}
// }

// 完成或失败后删除所有proto和pb文件
func deleteAllProtoAndPbFile() {
	protoFilesPath := getAllFilePath(toolPath+"/", ".proto")
	for _, protoFilePath := range protoFilesPath {
		os.Remove(protoFilePath)
	}

	pbFilesPath := getAllFilePath(toolPath+"/", ".pb")
	for _, pbFilePath := range pbFilesPath {
		os.Remove(pbFilePath)
	}

	bytesFilesPath := getAllFilePath(toolPath+"/", ".bytes")
	for _, bytesFilePath := range bytesFilesPath {
		os.Remove(bytesFilePath)
	}
}

// 判断对应路径文件/文件夹是否存在
func isFileExist(path string) bool {
	//os.Stat获取文件信息
	_, err := os.Stat(path)

	if err != nil {
		return os.IsExist(err)
	}

	return true
}

// 补全文件夹最后的/或\号
func completedPathStr(pathStr string) string {
	if pathStr[len(pathStr)-1:] != "\\" && pathStr[len(pathStr)-1:] != "/" {
		var bufferPath bytes.Buffer
		bufferPath.WriteString(pathStr)
		if strings.Index(pathStr, "\\") >= 0 {
			bufferPath.WriteString("\\")
		} else {
			bufferPath.WriteString("/")
		}
		pathStr = filepath.ToSlash(bufferPath.String())
	}

	return pathStr
}

// 读取配置并对相应的路径变量赋值
func setFilePaths() bool {
	file, err := os.Open("./目录配置.txt")
	if err != nil {
		fmt.Println("请先创建(目录配置.txt)到与此程序的同一个目录下")
		return false
	}

	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineStr := scanner.Text()
		if strings.Index(lineStr, "<proto>") >= 0 {
			pathStr := strings.ReplaceAll(lineStr, " ", "")
			pathStr = strings.ReplaceAll(pathStr, "<proto>", "")
			if isFileExist(pathStr) {
				protoFileDirPath = completedPathStr(pathStr)
			} else {
				fmt.Println("不存在此文件夹路径:" + pathStr + "，请确认路径正确后再进行提取操作")
				return false
			}
		} else if strings.Index(lineStr, "<pb>") >= 0 {
			pathStr := strings.ReplaceAll(lineStr, " ", "")
			pathStr = strings.ReplaceAll(pathStr, "<pb>", "")
			if isFileExist(pathStr) {
				compileFileDirPathList = append(compileFileDirPathList, completedPathStr(pathStr))
			} else {
				fmt.Println("不存在此文件夹路径:" + pathStr + "，请确认路径正确后再进行提取操作")
				return false
			}
		}
	}

	return true
}

// 获取当前路径所有proto文件的详细路径
func getAllFilePath(dirPath, ending string) []string {
	var filePaths []string
	rd, _ := ioutil.ReadDir(dirPath)
	for _, fi := range rd {
		if !fi.IsDir() {
			fileName := fi.Name()
			if strings.Index(fileName, ending) > 0 {
				filePaths = append(filePaths, completedPathStr(dirPath)+fileName)
			}
		}
	}
	return filePaths
}

// 复制文件方法
func copy(src, dst string) error {
	// 打开原文件
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		return err
	}

	if !sourceFileStat.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", src)
	}
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	// 删除目标路径文件
	_, err = os.Stat(dst)
	if err == nil {
		os.Remove(dst)
	}

	// 创建目标路径文件
	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	if err != nil {
		panic(err)
	}

	buf := make([]byte, 64)
	for {
		n, err := source.Read(buf)
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 {
			break
		}
		if _, err := destination.Write(buf[:n]); err != nil {
			return err
		}
	}
	return err
}

func createMessageDefineFile(msgDefinePath string) {
	//所有proto文件内容
	allProtoContent := ""

	fs, _ := ioutil.ReadDir(protoFileDirPath)
	for _, file := range fs {
		fileExt := path.Ext(file.Name())
		if fileExt == protoExtName {
			file, err := os.Open(protoFileDirPath + "/" + file.Name())
			if err != nil {
				log.Fatal(err)
			}
			defer file.Close()
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				lineText := scanner.Text()
				allProtoContent = allProtoContent + lineText + "\n"
			}
		}
	}

	// 创建目标路径文件
	destination, err := os.Create(msgDefinePath)
	if err != nil {
		panic(err)
	}
	defer destination.Close()
	destination.Write([]byte("return {\n"))

	pattenStr := "@id=([0-9]+)+[\n]+message+[\\s]+(\\w+)"
	patten := regexp.MustCompile(pattenStr)
	submatchStr := patten.FindAllStringSubmatch(allProtoContent, -1)
	messageDict := make(map[int]string)
	var messageIdList []int
	for _, str := range submatchStr {
		msgKey := -1
		isMsgExist := false
		for k, v := range str {
			if k == 1 {
				msgKey, err = strconv.Atoi(v)
				if err != nil {
					panic("消息id:" + v + " 为非数字！")
				}
				_, isMsgExist = messageDict[msgKey]
				if !isMsgExist {
					messageDict[msgKey] = ""
				}
			}
			if k == 2 {
				if !isMsgExist {
					messageDict[msgKey] = v
				} else {
					panic("消息id重复，重复id为:" + strconv.Itoa(msgKey) + ",消息名为:" + messageDict[msgKey] + " 和 " + v)
				}
			}
		}
		if msgKey != -1 {
			messageIdList = append(messageIdList, msgKey)
		}
	}
	sort.Ints(messageIdList)
	for i := 0; i < len(messageIdList); i++ {
		content := ""
		msgKey := messageIdList[i]
		strTail := ",\n"
		lastStrTail := "\n"
		content = content + "	[" + strconv.Itoa(msgKey) + "] = "
		content = content + "\"" + messageDict[msgKey] + "\""
		if i < len(messageIdList)-1 {
			content = content + strTail
		} else {
			content = content + lastStrTail
		}
		if _, err := destination.Write([]byte(content)); err != nil {
			panic(err)
		}
	}

	destination.Write([]byte("}"))
}

// 暂停
func pause() {
	fmt.Println("请按任意键继续...")

	if err := keyboard.Open(); err != nil {
		panic(err)
	}

	defer func() {
		_ = keyboard.Close()
	}()

	for {
		_, _, err := keyboard.GetKey()
		if err != nil {
			panic(err)
		} else {
			break
		}
	}
}
