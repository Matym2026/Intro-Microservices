# Intro-Microservices

Arquitectura de microservicios con cuatro APIs independientes en lenguajes distintos. Cada API usa su propia base de datos SQLite, se ejecuta en su propio contenedor Docker y se orquesta con Docker Compose.

| API | Lenguaje | Funcionalidad | Puerto | Base de datos | Volumen |
|---|---|---|---|---|---|
| Users API | Python (Flask) | Gestión de usuarios | 8000 | `users.db` | `users_data` |
| Auth API | Java (Javalin) | Autenticación y login | 8001 | `auth.db` | `auth_data` |
| Orders API | Go (`net/http`) | Gestión de pedidos | 8002 | `orders.db` | `orders_data` |
| Products API | JavaScript (Express) | Gestión de productos | 8003 | `products.db` | `products_data` |

Las APIs son independientes: no se comunican entre sí y cada una accede únicamente a su propia base de datos.

## Estructura del repositorio

```
Intro-Microservices/
├── docker-compose.yml
├── README.md
├── users-api/       app.py · requirements.txt · Dockerfile
├── auth-api/        src/main/java/App.java · pom.xml · Dockerfile
├── orders-api/      main.go · go.mod · Dockerfile
└── products-api/    index.js · package.json · Dockerfile
```

Cada API crea automáticamente su archivo `.db` y sus tablas al iniciar si no existen. La ruta de la base de datos se define con la variable `DB_PATH` (en Docker: `/data/<nombre>.db`, carpeta montada como volumen).

## Requisitos

- Docker Desktop (incluye Docker Compose v2), abierto y en estado "Engine running".
- Git (para clonar el repositorio).
- Para probar: `curl` (en Windows PowerShell usar `curl.exe`) o Postman.

Verificar la instalación:

```bash
docker --version
docker compose version
```

## Ejecutar la arquitectura

1. Clonar el repositorio y entrar a la carpeta:

   ```bash
   git clone https://github.com/Matym2026/Intro-Microservices.git
   cd Intro-Microservices
   ```

2. Construir las imágenes y levantar los cuatro servicios:

   ```bash
   docker compose up -d --build
   ```

   La primera vez tarda varios minutos (descarga de imágenes y compilación de Java y Go).

3. Verificar que los cuatro contenedores estén en ejecución:

   ```bash
   docker compose ps
   ```

   Deben aparecer `users-api`, `auth-api`, `orders-api` y `products-api` en estado `running`. Java puede tardar unos segundos más en responder.

4. Verificar que cada API responde en su puerto:

   ```bash
   curl http://localhost:8000/health
   curl http://localhost:8001/health
   curl http://localhost:8002/health
   curl http://localhost:8003/health
   ```

   Cada una responde un JSON como `{"status":"ok","service":"users-api"}`.

## Comandos de Docker Compose

| Acción | Comando |
|---|---|
| Construir y levantar | `docker compose up -d --build` |
| Estado de los contenedores | `docker compose ps` |
| Logs de todos los servicios | `docker compose logs -f` |
| Logs de un servicio | `docker compose logs -f users-api` |
| Detener (conserva contenedores) | `docker compose stop` |
| Iniciar contenedores detenidos | `docker compose start` |
| Detener y eliminar contenedores (conserva datos) | `docker compose down` |
| Recrear contenedores | `docker compose up -d --force-recreate` |
| Ver volúmenes | `docker volume ls` |
| Eliminar contenedores **y datos** | `docker compose down -v` |

> **Cuidado:** `docker compose down -v` elimina los volúmenes y, con ellos, todas las bases de datos.

## Probar los endpoints

> **Windows:** en PowerShell usar `curl.exe` y comillas dobles escapadas en el JSON, por ejemplo `-d "{\"name\":\"Ana\"}"`. Los ejemplos de abajo funcionan tal cual en Git Bash, WSL, Linux y macOS. También puede usarse Postman (ver la sección correspondiente).

### Users API: http://localhost:8000

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/health` | Estado de la API |
| POST | `/users` | Registrar usuario |
| GET | `/users` | Listar usuarios |
| GET | `/users/{id}` | Consultar usuario por ID |
| PUT | `/users/{id}` | Actualizar usuario |
| DELETE | `/users/{id}` | Eliminar usuario |

```bash
# Registrar
curl -X POST http://localhost:8000/users -H "Content-Type: application/json" \
  -d '{"name":"Ana","email":"ana@mail.com","password":"1234"}'
# Respuesta 201: {"id":1,"name":"Ana","email":"ana@mail.com"}

# Listar
curl http://localhost:8000/users
# Respuesta 200: [{"id":1,"name":"Ana","email":"ana@mail.com"}]

# Consultar por ID
curl http://localhost:8000/users/1
# Respuesta 200: {"id":1,"name":"Ana","email":"ana@mail.com"}

# Actualizar
curl -X PUT http://localhost:8000/users/1 -H "Content-Type: application/json" \
  -d '{"name":"Ana Maria"}'
# Respuesta 200: {"id":1,"name":"Ana Maria","email":"ana@mail.com"}

# Eliminar
curl -X DELETE http://localhost:8000/users/1
# Respuesta 200: {"message":"Usuario eliminado"}
```

Errores: `404 {"error":"Usuario no encontrado"}` · `409 {"error":"El email ya está registrado"}` · `400` si faltan campos.

### Auth API: http://localhost:8001

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/health` | Estado de la API |
| POST | `/login` | Validar credenciales |
| GET | `/logs` | Historial de intentos de login |

Credenciales de prueba (se crean automáticamente en `auth.db`): `admin / admin123` y `user / user123`.

```bash
# Estado
curl http://localhost:8001/health
# Respuesta 200: {"status":"ok","service":"auth-api"}

# Login válido
curl -X POST http://localhost:8001/login -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
# Respuesta 200: {"valid":true,"message":"Credenciales válidas","username":"admin"}

# Login inválido
curl -X POST http://localhost:8001/login -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"incorrecta"}'
# Respuesta 401: {"valid":false,"message":"Credenciales inválidas"}

# Historial de intentos (guardado en auth.db)
curl http://localhost:8001/logs
# Respuesta 200: [{"id":1,"username":"admin","success":true,"created_at":"..."}, ...]
```

### Orders API: http://localhost:8002

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/health` | Estado de la API |
| POST | `/orders` | Crear pedido |
| GET | `/orders` | Listar pedidos |
| GET | `/orders/{id}` | Consultar pedido por ID |
| PUT | `/orders/{id}` | Actualizar estado del pedido |
| DELETE | `/orders/{id}` | Eliminar pedido |

```bash
# Crear
curl -X POST http://localhost:8002/orders -H "Content-Type: application/json" \
  -d '{"product":"Laptop","quantity":2,"total":1800.50}'
# Respuesta 201: {"id":1,"product":"Laptop","quantity":2,"total":1800.5,"status":"pendiente","created_at":"..."}

# Listar
curl http://localhost:8002/orders

# Consultar por ID
curl http://localhost:8002/orders/1

# Actualizar estado
curl -X PUT http://localhost:8002/orders/1 -H "Content-Type: application/json" \
  -d '{"status":"enviado"}'
# Respuesta 200: {"id":1,...,"status":"enviado",...}

# Eliminar
curl -X DELETE http://localhost:8002/orders/1
# Respuesta 200: {"message":"Pedido eliminado"}
```

Errores: `404 {"error":"Pedido no encontrado"}` · `400` si faltan `product` o `quantity` (mayor que 0).

### Products API: http://localhost:8003

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/health` | Estado de la API |
| POST | `/products` | Registrar producto |
| GET | `/products` | Listar productos |
| GET | `/products/{id}` | Consultar producto por ID |
| PUT | `/products/{id}` | Actualizar producto |
| DELETE | `/products/{id}` | Eliminar producto |

```bash
# Registrar
curl -X POST http://localhost:8003/products -H "Content-Type: application/json" \
  -d '{"name":"Mouse","description":"Mouse USB","price":12.5,"stock":10}'
# Respuesta 201: {"id":1,"name":"Mouse","description":"Mouse USB","price":12.5,"stock":10}

# Listar
curl http://localhost:8003/products

# Consultar por ID
curl http://localhost:8003/products/1

# Actualizar
curl -X PUT http://localhost:8003/products/1 -H "Content-Type: application/json" \
  -d '{"price":15,"stock":8}'
# Respuesta 200: {"id":1,"name":"Mouse","description":"Mouse USB","price":15,"stock":8}

# Eliminar
curl -X DELETE http://localhost:8003/products/1
# Respuesta 200: {"message":"Producto eliminado"}
```

Errores: `404 {"error":"Producto no encontrado"}` · `400` si faltan `name` o `price`.

### Probar con Postman

1. **New → HTTP Request**, elegir el método y escribir la URL (por ejemplo `http://localhost:8000/users`).
2. En POST y PUT: pestaña **Body → raw → JSON** y pegar el JSON de los ejemplos.
3. Pulsar **Send** y verificar el código de estado y la respuesta JSON.

## Comprobar la persistencia de los datos

Las bases de datos SQLite se guardan en volúmenes de Docker, por lo que sobreviven a la eliminación de los contenedores.

1. Crear datos en las cuatro APIs (ejemplos anteriores) y consultarlos.
2. Eliminar los contenedores (los volúmenes se conservan):

   ```bash
   docker compose down
   ```

3. Volver a levantar la arquitectura:

   ```bash
   docker compose up -d
   ```

4. Consultar nuevamente; los datos deben seguir presentes:

   ```bash
   curl http://localhost:8000/users
   curl http://localhost:8001/logs
   curl http://localhost:8002/orders
   curl http://localhost:8003/products
   ```

5. Opcional: comprobar los volúmenes y el archivo de base de datos dentro de un contenedor:

   ```bash
   docker volume ls
   docker compose exec users-api ls -l /data
   ```

## Solución de problemas

| Problema | Solución |
|---|---|
| `docker` no se reconoce como comando | Instalar Docker Desktop y reiniciar la terminal o VS Code |
| `Cannot connect to the Docker daemon` | Abrir Docker Desktop y esperar a que indique "Engine running" |
| `port is already allocated` | Detener lo que use los puertos 8000–8003 o cambiar el puerto izquierdo en `docker-compose.yml` |
| `curl: (7) Failed to connect` justo tras levantar | Esperar unos segundos (Java tarda más) y revisar `docker compose logs -f` |
| Los datos desaparecieron | Se ejecutó `docker compose down -v`; no usar `-v` |
| Cambios en el código no se reflejan | Reconstruir con `docker compose up -d --build` |
| Ver errores de un servicio | `docker compose logs --tail=100 <servicio>` |