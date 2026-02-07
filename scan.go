package main

import (
	"bufio"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"
	"os/user"
	"strings"
)

type User struct{
	Uid string
	Gid string
	Username string
	Name string
	HomeDir string
}

//scan сканирует новую папку а поиске гит репозиториев
func scan(folder string){
	fmt.Printf("Found folders:\n\n")

	repositories:=recursiveScanFolder(folder)
	filePath:=getDotFilePath()
	addNewSliceElementsToFile(filePath, repositories)

	fmt.Printf("\n\nSuccesfully added\n\n")
}

//Данная функция возвращает все файли .git и возвращает их пути
//записывая все в срез folders (рекурсивно)
func scanGitFolders(folders []string, folder string) []string{
	folder = strings.TrimSuffix(folder, "/")

	f, err:=os.Open(folder)
	if err!=nil{
		log.Fatal(err)
	}

	files, err:= f.ReadDir(-1)
	f.Close()
	if err!=nil{
		log.Fatal(err)
	}

	var path string
	for _, file :=range files{
		if file.IsDir(){
			path=folder+"/"+file.Name()
			
			if file.Name()==".git"{
				path=strings.TrimSuffix(path, "/.git")
				fmt.Println(path)
				folders = append(folders, path)
				continue
			}

			if file.Name()=="vendor" || file.Name()=="node_modules"{
				continue
			}

			folders=scanGitFolders(folders, path)
		}
	}

	return folders
}

//Данная функция запускает рекурсивный поиск git-repo, находящихся в 
//поддереве каталога folder
func recursiveScanFolder(folder string) []string{
	return scanGitFolders(make([]string, 0), folder)
}

//Эта функция возвращает путь к dot-файлу со списком репозиториев.
//Если его нет она создается
func getDotFilePath() string{
	usr, err:=user.Current()
	if err!=nil{
		log.Fatal(err)
	}

	dotFile:=usr.HomeDir + "/.gogitlocalstats"
	
	return dotFile
}

//Данная функция просто обновляет данные в нашем хранилище путей к
//репам пропуская дубликаты
func addNewSliceElementsToFile(filepath string, newRepos []string) {
	existingRepos:=parseFileLinesToSlice(filepath)
	repos:=joinSlice(newRepos, existingRepos)

	dumpStringSliceToFile(repos, filepath)
}

//Функция берет путь к файлу, и возвращает срез из путей в файле
func parseFileLinesToSlice(filePath string) []string{
	f:=openFile(filePath)

	defer f.Close()

	var lines []string

	scanner:=bufio.NewScanner(f)

	for scanner.Scan(){
		lines = append(lines, scanner.Text())
	}

	if err:= scanner.Err(); err!=nil{
		if err!= io.EOF{
			panic(err)
		}
	}

	return lines
}

//Соответственно создадим функцию для открытие файла
func openFile(path string) *os.File {
    f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
    if err != nil {
        panic(err)
    }
    return f
}


//просто объеденеяет два среза в один, пропуска дубликаты
func joinSlice(new []string, existing []string) []string{
	for _,i:=range new{
		if !sliceContains(existing, i){
			existing = append(existing, i)
		}
	}

	return existing
}

func sliceContains(existing []string, value string) bool{
	for _,v:=range existing{
		if v==value{
			return true
		}
	}

	return false
}

//Дання функция просто в путь который мы ему передали записывает 
//через лайн каждый путь репозиториев
func dumpStringSliceToFile(repos []string, filepath string){
	content:=strings.Join(repos, "\n")
	ioutil.WriteFile(filepath, []byte(content), 0755)
}