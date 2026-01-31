package Api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"tls-check/Modelos"
)

const ApiUrl string = "https://api.ssllabs.com/api/v2/"

func Informacion() (*Modelos.Info, error) {
	resp, err := http.Get(ApiUrl + "info")
	if err != nil {
		fmt.Println("No fue posible conectarse a ssl-labs: ", err)
		return nil, err
	}

	defer resp.Body.Close()
	if resp.StatusCode != 200 {

		fmt.Printf("Error %d en la peticion\n", resp.StatusCode)
		return nil, erroresAPI(resp.StatusCode)
	}

	var info Modelos.Info
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		fmt.Println(err)
	}

	return &info, nil
}

func Analizar(dominio string) (*Modelos.Host, error) {
	request := ApiUrl + "/analyze?host=" + dominio + "&all=done"
	return primerAnalisis(request)
}

func primerAnalisis(solicitud string) (*Modelos.Host, error) {
	resp, err := http.Get(solicitud + "&startNew=on")
	if err != nil {
		fmt.Println("No fue posible conectarse a ssl-labs: ", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, erroresAPI(resp.StatusCode)
	}

	var host Modelos.Host
	if err := json.NewDecoder(resp.Body).Decode(&host); err != nil {
		fmt.Println(err)
	}

	if host.Status != "READY" {
		return polling(solicitud, host)
	}
	return &host, nil
}

func polling(solicitud string, host Modelos.Host) (*Modelos.Host, error) {
	maxIntentos := 80
	intentos := 0

	for host.Status != "READY" {
		if intentos >= maxIntentos {
			return nil, errors.New("se excedio el tiempo máximo de espera para el análisis")
		}

		time.Sleep(15 * time.Second)
		intentos++

		resp, err := http.Get(solicitud)
		if err != nil {
			fmt.Println("No fue posible conectarse a ssl-labs: ", err)
			return nil, err
		}

		if resp.StatusCode != 200 {
			return nil, erroresAPI(resp.StatusCode)
		}

		if err := json.NewDecoder(resp.Body).Decode(&host); err != nil {
			return nil, errors.New("Hay un error procesando la respuesta")
		}

		resp.Body.Close()

	}

	return &host, nil
}

func erroresAPI(codigo int) error {
	switch codigo {
	// casos de error propios de la API
	case 400:
		return errors.New("Error 400, Problema con la invocacion")
	case 429:
		return errors.New("Error 429, Tasa de solicitudes de clientes demasiado alta o demasiadas evaluaciones nuevas demasiado rápido")
	case 500:
		return errors.New("Error 500, Error interno en la API")
	case 503:
		return errors.New("Error 503, Servicio no disponible")
	case 529:
		return errors.New("Error 529, Servicio sobrecargado")
	default:
		return errors.New("Error en la peticion")
	}
}
