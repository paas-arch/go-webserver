module example

go 1.26.2

tool github.com/paas-arch/go-webserver/codegen

require (
	github.com/paas-arch/go-webserver v0.1.0
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

// Пример собирается с библиотекой из этого же репозитория. Скопировал пример к себе — убери эту строку.
replace github.com/paas-arch/go-webserver => ../
