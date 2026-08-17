# BIA Backend

Esta es mi solución para la prueba técnica backend de BIA.

El proyecto fue desarrollado en Golang y permite consultar consumos de energía de uno o varios medidores utilizando información almacenada en una base de datos SQLite.

## Requisitos

Para ejecutar el proyecto es necesario tener instalado:

* Go 1.26 o superior.
* Git.
* SQLite (opcional, para consultar la base de datos manualmente).

Las dependencias del proyecto se descargan automáticamente mediante los archivos go.mod y go.sum.

Si es necesario reinstalar las dependencias, ejecutar:

go mod tidy

## Cómo ejecutar el proyecto

Abrir una terminal en la carpeta del proyecto y ejecutar:

go run .

El servidor quedará disponible en:

http://localhost:8080

## Ejecutar pruebas

go test

## Consultas disponibles

Consumo diario:

http://localhost:8080/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-06-10&kind_period=daily

Consumo semanal:

http://localhost:8080/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-06-26&kind_period=weekly

Consumo mensual:

http://localhost:8080/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-07-31&kind_period=monthly

También es posible consultar varios medidores al mismo tiempo:

http://localhost:8080/consumption?meters_ids=1,2,3&start_date=2023-06-01&end_date=2023-06-10&kind_period=daily

## Archivos principales

* main.go: punto de entrada del proyecto.
* main_test.go: pruebas unitarias.
* bia.db: base de datos SQLite.
* test_bia (1) (1).csv: archivo utilizado para cargar los datos de consumo.

## Observaciones

Se implementaron consultas diarias, semanales y mensuales. Actualmente los campos reactive_inductive, reactive_capacitive y exported se retornan con valores en cero, siguiendo la estructura solicitada en el documento de la prueba técnica.
