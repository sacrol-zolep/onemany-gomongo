TESTS_BINARY=testsApp 

## up: inicia todos los contenedores
up:
	@echo "Inicindo imagenes docker.."
	docker compose up -d 
	@echo "Imagenes Docker iniciadas!"

# Generando ejecutables de todos los servicios 
up_build: build_tests
	@echo "Deteniendo imagenes docker... "
	docker compose down
	@echo "Construyendo y reiniciando imagenes docker"
	docker compose up --build -d 
	@echo "Imagnes docker construidas y en servicio!"

# Deteniendo y liberando recursos de servicios 
down:
	@echo "Detenidendo docker compose"
	docker compose down
	@echo "Hecho!"

# Compilando servicio
build_tests:
	@echo "Generando binario de servicio Broker"
	cd ../back-end/tests-service/ && env GOOS=linux CGO_ENABLED=0 go build -o ${TESTS_BINARY} ./cmd/api
	@echo "Hecho!"

