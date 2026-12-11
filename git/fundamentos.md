# Git: fundamentos

Clase del viernes 11 de diciembre de 2026. Primero se leen las secciones 1 a 7, después se hace la práctica de la sección 8 en una carpeta aparte (nunca en este repositorio).

## 1. Las cuatro zonas de Git

```
 CARPETA DE TRABAJO     STAGING (índice)        REPOSITORIO LOCAL        REMOTO (GitHub)
 ──────────────────     ────────────────        ─────────────────        ───────────────
 tus archivos tal       lo que vas a meter      la historia de           la copia en
 como están ahora       en el próximo commit    commits (.git/)          internet

        │  git add  ──────►    │  git commit ─────►    │  git push ──────────►   │
        │                      │                       │                         │
        │  ◄────── git restore │                       │  ◄─────────── git pull  │
```

Un **commit** es una foto de todo el proyecto en un momento dado, con un mensaje que explica el cambio. Cada commit apunta a su commit anterior: así se forma la historia.

## 2. Configuración (una sola vez por computadora)

```bash
git config --global user.name "Tu Nombre"
git config --global user.email "tu-correo@ejemplo.com"
git config --global init.defaultBranch main
```

Ver la configuración actual:

```bash
git config --global --list
```

## 3. El ciclo de todos los días

| Comando | Qué hace |
|---|---|
| `git status` | Qué cambió y qué está en staging. **Úsalo antes de cada comando.** |
| `git diff` | Cambios que todavía NO están en staging |
| `git diff --staged` | Cambios que SÍ van a entrar en el próximo commit |
| `git add archivo.go` | Pasa un archivo a staging |
| `git add .` | Pasa todo lo de la carpeta actual a staging |
| `git restore archivo.go` | Descarta los cambios de la carpeta de trabajo (¡se pierden!) |
| `git restore --staged archivo.go` | Saca un archivo de staging sin perder los cambios |
| `git commit -m "mensaje"` | Crea el commit con lo que está en staging |
| `git log --oneline --graph` | Historia compacta, con el dibujo de las ramas |

## 4. Mensajes de commit (Conventional Commits)

Este repositorio usa el formato `tipo: descripción en inglés, en minúscula`:

| Tipo | Cuándo |
|---|---|
| `feat:` | Algo nuevo (un ejercicio resuelto, una función) |
| `fix:` | Arreglo de un error |
| `docs:` | Solo documentación (READMEs, notas) |
| `test:` | Solo tests |
| `refactor:` | Reordenar código sin cambiar lo que hace |
| `chore:` | Mantenimiento (`.gitignore`, configuración) |

Ejemplos: `feat: solve day 4 exercises`, `docs: add notes on slices`.

## 5. `.gitignore`

Lista de archivos que Git no debe ver nunca: compilados, contraseñas, certificados. Este repositorio ignora, entre otros, `.env`, `*.p12` (certificados del SRI) y `.DS_Store`.

> Si un secreto ya entró en un commit y se subió, borrarlo después no alcanza: queda en la historia. Hay que cambiar la contraseña o el certificado.

## 6. Ramas y merge

Una **rama** es una línea de trabajo paralela. Sirve para probar algo sin romper `main`.

```bash
git switch -c nombre-rama   # crear una rama y pasarse a ella
git switch main             # volver a main
git branch                  # listar ramas (la actual tiene *)
git merge nombre-rama       # traer los commits de esa rama a la rama actual
git branch -d nombre-rama   # borrar la rama ya mezclada
```

### Merge fast-forward (avance rápido)

Si `main` no cambió mientras trabajabas en la rama, Git solo mueve la etiqueta `main` hacia adelante. No crea commit nuevo.

```
 Antes:   A ── B  (main)
                \
                 C  (bebidas)

 Después: A ── B ── C  (main, bebidas)
```

### Merge de tres vías

Si las dos ramas avanzaron, Git crea un **commit de merge** con dos padres.

```
 Antes:   A ── B ── D  (main)
                \
                 C  (precios)

 Después: A ── B ── D ── M  (main)
                \       /
                 C ─────
```

### Conflicto

Si las dos ramas cambiaron **la misma línea**, Git no puede decidir y te pregunta. Marca el archivo así:

```
<<<<<<< HEAD
lo que dice tu rama actual (main)
=======
lo que dice la rama que estás trayendo
>>>>>>> precios
```

Para resolverlo:

1. Abrir el archivo y dejar el texto final que quieras.
2. Borrar las tres líneas de marcas (`<<<<<<<`, `=======`, `>>>>>>>`).
3. `git add archivo` para avisar que está resuelto.
4. `git commit` para cerrar el merge.

¿Te arrepentiste en medio del conflicto? `git merge --abort` deja todo como estaba antes del merge.

## 7. GitHub y deshacer cambios

| Comando | Qué hace |
|---|---|
| `git push origin main` | Sube tus commits a GitHub |
| `git pull` | Baja los commits de GitHub y los mezcla |
| `git fetch` | Baja los commits de GitHub sin mezclar (para mirar primero) |
| `git revert <hash>` | Crea un commit nuevo que deshace otro. **Seguro**: no borra historia |
| `git reset --soft HEAD~1` | Deshace el último commit, los cambios quedan en staging |
| `git reset --hard <hash>` | ⚠️ Borra commits y cambios sin vuelta atrás |

Reglas de seguridad:

- En commits que ya subiste a GitHub, usa `git revert`, nunca `reset`.
- Nunca uses `git push --force` en `main`.
- Antes de un comando que borra (`restore`, `reset --hard`), corre `git status` y lee.

## 8. Práctica (en una carpeta aparte)

Escribe cada comando tú mismo. Los hashes (como `7b2321a`) en tu pantalla serán distintos: es normal.

### Parte A: el primer commit

```bash
mkdir ~/practica-git && cd ~/practica-git
git init
printf 'pan\nleche\n' > lista.txt
git status
```

Salida esperada (resumen):

```
On branch main

No commits yet

Untracked files:
	lista.txt
```

```bash
git add lista.txt
git status --short
```

```
A  lista.txt
```

`A` significa *added*: está en staging.

```bash
git commit -m "feat: add shopping list"
```

```
[main (root-commit) 7b2321a] feat: add shopping list
 1 file changed, 2 insertions(+)
```

### Parte B: ver un cambio antes de guardarlo

```bash
printf 'pan\nleche\nhuevos\n' > lista.txt
git diff
```

```
 pan
 leche
+huevos
```

El `+` es la línea nueva. Guárdalo:

```bash
git add lista.txt
git commit -m "feat: add eggs"
```

### Parte C: rama y merge fast-forward

```bash
git switch -c bebidas
printf 'agua\njugo\n' > bebidas.txt
git add bebidas.txt
git commit -m "feat: add drinks list"
git switch main
git merge bebidas
```

```
Updating cea5057..3166a48
Fast-forward
 bebidas.txt | 2 ++
```

```bash
git log --oneline --graph
```

```
* 3166a48 feat: add drinks list
* cea5057 feat: add eggs
* 7b2321a feat: add shopping list
```

Una línea recta: no hubo commit de merge. Borra la rama, ya no hace falta:

```bash
git branch -d bebidas
```

### Parte D: provocar un conflicto y resolverlo

En una rama nueva cambia la leche a descremada:

```bash
git switch -c precios
printf 'pan\nleche descremada\nhuevos\n' > lista.txt
git commit -am "fix: use skim milk"
```

`-am` hace `add` y `commit` juntos, solo para archivos que Git ya conoce.

Vuelve a `main` y cambia **la misma línea** de otra forma:

```bash
git switch main
printf 'pan\nleche entera\nhuevos\n' > lista.txt
git commit -am "fix: use whole milk"
git merge precios
```

```
Auto-merging lista.txt
CONFLICT (content): Merge conflict in lista.txt
Automatic merge failed; fix conflicts and then commit the result.
```

Mira el archivo:

```bash
cat lista.txt
```

```
pan
<<<<<<< HEAD
leche entera
=======
leche descremada
>>>>>>> precios
huevos
```

```bash
git status --short
```

```
UU lista.txt
```

`UU` significa que los dos lados lo modificaron y falta resolver. Ábrelo con `nvim lista.txt`, deja solo `leche entera` y borra las tres líneas de marcas. El archivo debe quedar:

```
pan
leche entera
huevos
```

Cierra el merge:

```bash
git add lista.txt
git commit --no-edit
git log --oneline --graph
```

```
*   4e82051 Merge branch 'precios'
|\
| * fcfdfe4 fix: use skim milk
* | 4f5dc3d fix: use whole milk
|/
* 3166a48 feat: add drinks list
* cea5057 feat: add eggs
* 7b2321a feat: add shopping list
```

Ese dibujo es el merge de tres vías de la sección 6: dos ramas que se separan y se vuelven a juntar en el commit de merge.

### Parte E: limpiar

```bash
cd ~ && rm -rf ~/practica-git
```

## 9. Lunes 14 de diciembre: preparar el commit de la semana

En este repositorio, antes de subir:

1. `git status` para ver qué archivos cambiaron.
2. `git diff` para leer cada cambio. Si aparece algo que no quieres subir, se corrige antes.
3. `git add` de los archivos de la semana.
4. `git diff --staged` para revisar exactamente lo que va a entrar.
5. `git commit -m "feat: solve days 4 to 6 exercises"` (ajusta el mensaje a lo que hiciste).
6. `git log --oneline -3` para confirmar.
7. `git push origin main`.
