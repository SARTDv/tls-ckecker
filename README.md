
# Tls checker


Una app con vistas web cuyo fin es analizar dominios centrandose en la seguridad de los mismos, utiliza la API SSLLabs para esto, ademas la seccion logica del codigo esta escrita en Golang


## Installacion y Uso


1. Clonar este repositorio y entrar en su carpeta

2. Ejecutar el comando para construir el proyecto
```bash
   go build
```

3. Ejecutar el comando para iniciar el proyecto
```bash
   ./tls-check
```

Una vez ejecutado el comando, este imprime informacion del puerto libre en donde se encuentra la seccion grafica con la que el usuario puede interactuar


## Estructura


El proyecto esta dividido en 4 tareas principales cuya funcion esta descrita en el nombre de la carpeta que lo contiene, estas son:

- `Api`: Hace referencia a toda forma de comunicacion del proyecto con la API de sslLabs
- `Models`: Definicion de estructuras necesarias segun la respuesta de API
- `Controlador`: Se encarga de conectar la seccion grafica con las llamadas a API
- `Templates`: Aqui se guarda toda relacion con la seccion grafica, esta compuesta unicamente por archivos html

  
## Autor


- [sartDv](https://github.com/SARTDv)
