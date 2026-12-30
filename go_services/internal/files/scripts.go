// fisier in care se gasesc functiile. necesare gestiunii de scripturi in docker
package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// un folder pentru fiecare script de forma dir/id_script/nume_script
type ScriptStore struct {
	dir string // cale absoluta
}

// functie care se ocupa cu crearea folder-ului in care se afla scripturile, intoarce calea absoliuta
func NewScriptStore(dir string) (*ScriptStore, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("folderul scripturilor %s: %w", abs, err)
	}
	return &ScriptStore{dir: abs}, nil
}

func (s *ScriptStore) Save(id bson.ObjectID, script_name string, content []byte) (string, error) {

	//etapa1: cream folder scriptului, cel care are ca nume id-ul scriptului
	folder := filepath.Join(s.dir, id.Hex())
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	//etapa2: cream folder-ul inc care vrem sa scriem
	path := filepath.Join(folder, filepath.Base(script_name))

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	//etapa3: scriem continutul folder-ului
	if _, err := file.Write(content); err != nil {
		file.Close()
		os.Remove(path)
		os.Remove(folder)
		return "", err
	}

	return path, file.Close()
}

// Remove sterge fisierul si folderul lui, dar doar daca e in folderul gestionat de noi:
// un script adaugat prin JSON poate avea store_path oriunde, iar acela nu e al nostru.
func (s *ScriptStore) Remove(storePath string) error {
	if s.Owns(storePath) == false {
		return nil
	}
	//stergem folderul in care se alfa scriptul, impreun cu continutul folder-ului ceva de genul asta
	return os.RemoveAll(filepath.Dir(storePath))
}

// ne spune daca foserul nostru se afla in fisierul care trebuie
func (s *ScriptStore) Owns(storePath string) bool {
	rel, err := filepath.Rel(s.dir, storePath)
	return err == nil && !strings.HasPrefix(rel, "..") && strings.Count(rel, string(filepath.Separator)) == 1
}

// Dir intoarce folderul scripturilor (cale absoluta).
func (s *ScriptStore) Dir() string {
	return s.dir
}
