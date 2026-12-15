package main // API local para practicar sin internet.
import (
	"log"      // Indicamos la dirección.
	"net/http" // Respondemos a Moquis.
	"time"     // Simulamos latencia.
)

func main() { // Iniciamos la demostración.
	http.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) { // Permitimos probar Cancelar.
		select {
		case <-time.After(10 * time.Second):
			w.WriteHeader(204) // Terminamos tras diez segundos.
		case <-r.Context().Done():
			return
		} // Respetamos cancelación.
	})
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) { // Simulamos creación.
		w.Header().Set("Content-Type", "application/json") // Devolvemos JSON.
		w.WriteHeader(201)                                 // Respondemos con el estado esperado.
		w.Write([]byte(`{"created":true,"id":42}`))        // No almacenamos datos.
	})
	http.HandleFunc("/users/42", func(w http.ResponseWriter, r *http.Request) { // Perfil ficticio.
		w.Header().Set("Content-Type", "application/json")                                                                                              // Indicamos el formato.
		w.Write([]byte(`{"id":42,"name":"Ada","role":"developer","active":true,"projects":["Moquis","Atlas"],"team":{"name":"Platform","members":4}}`)) // Datos de demostración.
	})
	log.Print("http://127.0.0.1:18323/users/42")           // Mostramos la URL.
	log.Fatal(http.ListenAndServe("127.0.0.1:18323", nil)) // Escuchamos solo en la máquina local.
}
