# Elección de la imagen base del contenedor de test

## Para qué es la imagen

Sirve para ejecutar los tests de Easyturno. Al lanzarla ejecuta just test sobre el código del repositorio y dice que tests pasan.

## Criterio

Como criterio principal se tendrá en cuenta el tiempo que tarda en pasar los tests. La imagen se construye una vez y se ejecuta ciento de veces así que importa cuanto tarda. Ganará la herramienta que tarde menor tiempo. Empatan si se solapan sus medias. Para desempatar tendremos en cuenta el tamaño comprimido, ya que si empataran, son equivalentes, así que escogeríamos la que tardaría menos en descargar alguien externo.

## Requisito

Las opciones deben tener soporte para Go 1.27.5

## Opciones

Las opciones son: [golang:1.27.5-alpine3.25](https://hub.docker.com/_/golang), [golang:1.27.5-trixie](https://hub.docker.com/_/golang), [debian:trixie-slim](https://hub.docker.com/_/debian), [alpine:3,25](https://hub.docker.com/_/alpine), [cgr.dev/chainguard/go](https://hub.docker.com/r/chainguard/go).

Se han medido los tiempos con Hyperfine:

![Medicion de contenedores con Hyperfine](../img/Objetivo-5/mediciones-contenedor.png)

## Elección

Se puede observar como practicamente las 5 empatan, así que se aplicaría el desempate.

![Tamaño de los contenedores](../img/Objetivo-5/espacio-contenedor.png)

Se debe observar la columna CONTENT SIZE que indica el peso de lo que descarga comprimido, y es lo que debemos tener en cuenta para el desempate

Se puede ver que gana golang:1.27.5-alpine3.25 con 77.2 mb de peso.

## Comprobaciones del contenedor

Se borra la imagen en local para que se descargue de DockerHub, se ejecuta con un usuario distinto del de la imagen y sin permisos de escritura.

![Tests con dockerhub](../img/Objetivo-5/tests-dockerhub.png)

Se procede a ver el contenido de la imagen, donde se ejecuta con tester. El directorio de trabajo esta vacío y trae Go 1.27.5 y just

![Contenido de la imagen](../img/Objetivo-5/contenido-imagen.png)

Aquí se ve como se ejecuta el contenedor en la Action:

![Ejecucion contenedor en la Action](../img/Objetivo-5/action-tests.png)