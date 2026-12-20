# Elección de la imagen base del contenedor de test

## Para qué es la imagen

Sirve para ejecutar los tests de Easyturno. Al lanzarla ejecuta just tesst sobre el código del repositorio y dice que tests pasan.

## Criterio

Como criterio principal se tendrá en cuenta el tiempo que tarda en pasar los tests. La imagen se construye una vez y se ejecuta ciento de veces así que importa cuanto tarda. Ganará la herramienta que tarde menor tiempo.