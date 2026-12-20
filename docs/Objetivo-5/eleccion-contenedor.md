# Elección de la imagen base del contenedor de test

## Para qué es la imagen

Sirve para ejecutar los tests de Easyturno. Al lanzarla ejecuta just tesst sobre el código del repositorio y dice que tests pasan.

## Criterio

Como criterio principal se tendrá en cuenta el tiempo que tarda en pasar los tests. La imagen se construye una vez y se ejecuta ciento de veces así que importa cuanto tarda. Ganará la herramienta que tarde menor tiempo.

## Requisito

Las opciones deben tener soporte para Go 1.27.5

## Opciones

Las opciones son: ![golang:1.27.5-alpine3.25](https://hub.docker.com/_/golang), ![golang:1.27.5-trixie](https://hub.docker.com/_/golang), ![debian:trixie-slim](https://hub.docker.com/_/debian), ![alpine:3,25](https://hub.docker.com/_/alpine), ![cgr.dev/chainguard/go](https://hub.docker.com/r/chainguard/go).

Se han medido los tiempos con Hyperfine:

