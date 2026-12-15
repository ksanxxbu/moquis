package main // Administramos la carpeta elegida por el usuario.

import (
	"crypto/rand"                              // Creamos nombres temporales únicos.
	"crypto/sha256"                            // Detectamos cambios externos.
	"encoding/json"                            // Comprobamos plantillas y preferencias.
	"errors"                                   // Distinguimos conflictos.
	"fmt"                                      // Representamos la huella.
	"github.com/wailsapp/wails/v2/pkg/runtime" // Mostramos diálogos nativos.
	"io/fs"                                    // Recorremos la colección.
	"os"                                       // Operamos dentro de una raíz limitada.
	"path/filepath"                            // Combinamos rutas.
	"strings"                                  // Comprobamos extensiones.
)

func profile() (string, error) { // Compartimos la ubicación de la CLI.
	dir := os.Getenv("MOQUIS_HOME") // Admitimos perfiles temporales.
	if dir == "" {                  // Consultamos la configuración del sistema.
		base, err := os.UserConfigDir() // Buscamos la carpeta de usuario.
		if err != nil {
			return "", err
		} // Comunicamos el fallo.
		dir = filepath.Join(base, "moquis") // Separamos los archivos de la aplicación.
	}
	return dir, os.MkdirAll(dir, 0700) // Restringimos los permisos.
}
func (a *App) Workspace(choose bool) (string, error) { // Restauramos o elegimos una carpeta.
	a.files.Lock()
	defer a.files.Unlock() // Evitamos cambiar de carpeta durante una escritura.
	dir, err := profile()  // Recuperamos el perfil.
	if err != nil {
		return "", err
	} // Comprobamos permisos.
	path := filepath.Join(dir, "workspace") // Recordamos solo la ruta.
	if !choose {                            // Recuperamos la selección anterior.
		data, _ := os.ReadFile(path) // La primera ejecución puede no tener carpeta.
		a.workspace = string(data)   // Restauramos el estado.
		return a.workspace, nil      // Entregamos la ruta.
	}
	folder, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{CanCreateDirectories: true}) // Selección explícita.
	if err != nil || folder == "" {
		return "", err
	} // Mantenemos la selección anterior al cancelar.
	if err = os.WriteFile(path, []byte(folder), 0600); err != nil {
		return "", err
	} // Persistimos la elección.
	a.workspace = folder // Activamos el proyecto.
	return folder, nil   // Mostramos el nombre.
}
func (a *App) List() ([]string, error) { // Enumeramos archivos JSON y carpetas.
	a.files.Lock()
	defer a.files.Unlock()                // Conservamos la raíz.
	root, err := os.OpenRoot(a.workspace) // Restringimos las rutas.
	if err != nil {
		return nil, err
	} // Comunicamos si se movió la carpeta.
	defer root.Close()                                                                   // Cerramos la referencia.
	paths := []string{}                                                                  // Construimos el árbol.
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error { // Enumeramos nombres.
		if err != nil {
			return err
		} // Avisamos de permisos insuficientes.
		if path == "." {
			return nil
		} // Omitimos la raíz.
		if d.IsDir() { // Revisamos directorios.
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" {
				return fs.SkipDir
			} // Omitimos metadatos.
			paths = append(paths, path+"/") // Marcamos carpetas.
		} else if d.Type().IsRegular() && strings.HasSuffix(path, ".json") {
			paths = append(paths, path)
		} // Seleccionamos JSON regulares.
		return nil // Continuamos.
	})
	return paths, err // Entregamos el inventario.
}
func fingerprint(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) } // Identificamos una versión del contenido.
func (a *App) Read(path string) ([]string, error) { // Abrimos una plantilla.
	a.files.Lock()
	defer a.files.Unlock()                // Serializamos el acceso.
	root, err := os.OpenRoot(a.workspace) // Abrimos el proyecto.
	if err != nil {
		return nil, err
	} // Comprobamos la carpeta.
	defer root.Close() // Cerramos la raíz.
	if filepath.Ext(path) != ".json" {
		return nil, errors.New("JSON")
	} // Limitamos formatos.
	data, err := root.ReadFile(path)                      // Cargamos el archivo seleccionado.
	return []string{string(data), fingerprint(data)}, err // Adjuntamos la versión original.
}
func (a *App) Write(path, data, revision string) (string, error) { // Guardamos con detección de conflictos.
	a.files.Lock()
	defer a.files.Unlock() // Evitamos escrituras simultáneas.
	if !json.Valid([]byte(data)) || filepath.Ext(path) != ".json" {
		return "", errors.New("JSON")
	} // Revisamos el formato.
	root, err := os.OpenRoot(a.workspace) // Restringimos el destino.
	if err != nil {
		return "", err
	} // Informamos del fallo.
	defer root.Close() // Liberamos la raíz.
	if err = root.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	} // Creamos carpetas necesarias.
	tmp := filepath.Join(filepath.Dir(path), "."+rand.Text()) // Guardamos en el mismo disco.
	if err = root.WriteFile(tmp, []byte(data), 0600); err != nil {
		return "", err
	} // Escribimos una copia privada.
	defer root.Remove(tmp) // Limpiamos la copia tras cualquier fallo.
	if revision == "" {    // Para archivos nuevos exigimos un destino libre.
		err = root.Link(tmp, path) // Publicamos sin sobrescribir.
	} else { // Para editar comprobamos la huella.
		old, readErr := root.ReadFile(path) // Leemos la versión actual.
		if readErr != nil || fingerprint(old) != revision {
			return "", errors.New("CONFLICT")
		} // Evitamos perder cambios ajenos.
		err = root.Rename(tmp, path) // Reemplazamos de forma atómica.
	}
	return fingerprint([]byte(data)), err // Actualizamos la huella tras guardar.
}
func (a *App) Manage(action, path, dest string) error { // Administramos archivos y carpetas vacías.
	a.files.Lock()
	defer a.files.Unlock()                // Serializamos operaciones.
	root, err := os.OpenRoot(a.workspace) // Confinamos las rutas.
	if err != nil {
		return err
	} // Revisamos la carpeta.
	defer root.Close() // Liberamos recursos.
	if action == "mkdir" {
		return root.Mkdir(path, 0700)
	} // Creamos un directorio.
	info, err := root.Lstat(path) // Comprobamos el tipo del elemento.
	if err != nil {
		return err
	} // Avisamos si ya no existe.
	if !info.IsDir() && filepath.Ext(path) != ".json" {
		return errors.New("JSON")
	} // Limitamos extensiones.
	if action == "delete" {
		return root.Remove(path)
	} // Solo eliminamos directorios vacíos o archivos individuales.
	if action == "move" { // Comprobamos el destino.
		if _, err := root.Lstat(dest); !os.IsNotExist(err) {
			return errors.New("CONFLICT")
		} // Evitamos reemplazar otra entrada.
		return root.Rename(path, dest) // Movemos dentro de la carpeta.
	}
	return errors.New("ACTION") // Rechazamos acciones desconocidas.
}

// Index reúne metadatos para buscar sin transferir cuerpos ni cabeceras.
func (a *App) Index() (map[string]map[string]string, error) {
	paths, err := a.List() // Reutilizamos el recorrido limitado a la carpeta elegida.
	if err != nil {
		return nil, err
	} // Avisamos si ya no existe.
	a.files.Lock()                        // Fijamos el directorio durante la lectura.
	defer a.files.Unlock()                // Liberamos el acceso una vez indexado.
	root, err := os.OpenRoot(a.workspace) // Confinamos los accesos.
	if err != nil {
		return nil, err
	} // Comprobamos permisos.
	defer root.Close()                      // Liberamos la referencia.
	index := map[string]map[string]string{} // Preparamos el índice.
	for _, path := range paths {            // Recorremos los JSON y las carpetas.
		if !strings.HasSuffix(path, ".json") {
			continue
		} // Saltamos directorios.
		info, err := root.Stat(path) // Consultamos el tamaño.
		if err != nil || info.Size() > 1<<20 {
			continue
		} // Dejamos archivos grandes para apertura manual.
		content, err := root.ReadFile(path) // Leemos una plantilla.
		if err != nil {
			continue
		} // Aislamos archivos inaccesibles.
		var item struct {
			Method string
			URL    string
		} // Extraemos solo los campos de búsqueda.
		if json.Unmarshal(content, &item) != nil {
			continue
		} // Aislamos errores JSON.
		if item.Method == "" && item.URL == "" {
			item.Method = "ENV"
		} // Identificamos posibles entornos.
		index[path] = map[string]string{"method": item.Method, "url": item.URL} // Indexamos por ruta.
	}
	return index, nil // Devolvemos metadatos.
}
