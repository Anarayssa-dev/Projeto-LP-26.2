package cli

import(
	"bufio"
	"os"
    "strings"
)

func FileToSlice(fileName string) ([]string, error){

	//Lendo o arquivo
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)//criando um novo leitor para o arquivo em questão

	var ipsSlice []string

	//Adicionando ao slice linha por linha
	for scanner.Scan() {	//scanner.Scan() retorna True se tiver outra linha para ler
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			ipsSlice = append(ipsSlice, line)
		}
	}
	
	err = scanner.Err()
	if err != nil {
		return nil, err
	}

	return ipsSlice,nil
}
