// Спецификации и архивные исходники evidence не входят в сборку микросервиса.
// Граница модуля исключает spec/ из корневых go list ./... и go mod vendor.
module github.com/victor-diditskiy/stratlab/spec

go 1.26.2
