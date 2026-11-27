# Miniactividad: 4 microservicios (Python, Java, Go, JavaScript) + SQLite + Docker Compose

4 APIs · 4 contenedores · 4 bases SQLite · 4 volúmenes. **Sin comunicación entre APIs** (el profesor lo indicó explícitamente).

| API | Lenguaje | Framework | Puerto | Base de datos | Volumen |
|---|---|---|---|---|---|
| Users | Python 3.12 | Flask | 8000 | `users.db` | `users_data` |
| Auth | Java 17 | Javalin | 8001 | `auth.db` | `auth_data` |
| Orders | Go 1.22 | `net/http` (librería estándar) | 8002 | `orders.db` | `orders_data` |
| Products | JavaScript (Node 20) | Express | 8003 | `products.db` | `products_data` |

## 1. Estructura del repositorio

```
microservicios-sqlite/
├── docker-compose.yml
├── README.md
├── .gitignore
├── users-api/        requirements.txt · app.py · Dockerfile
├── auth-api/         pom.xml · src/main/java/App.java · Dockerfile
├── orders-api/       go.mod · main.go · Dockerfile
└── products-api/     package.json · index.js · Dockerfile
```

Cada API lee la variable `DB_PATH`. En Docker vale `/data/<nombre>.db` (carpeta montada como volumen); local, por defecto `data/<nombre>.db`. Cada API crea la carpeta, el archivo `.db` y sus tablas si no existen.

## 2. Por qué estas tecnologías

- **Flask**: una API completa en un solo archivo; `sqlite3` ya viene con Python (sin dependencia extra).
- **Javalin**: Spring Boot necesita mucha configuración; Javalin define rutas en una línea cada una, y se empaqueta en un solo `.jar` con Maven (`pom.xml`).
- **Go con `net/http`**: desde Go 1.22 el enrutador estándar soporta `GET /orders/{id}`, así que no hace falta framework. El driver `modernc.org/sqlite` está escrito en Go puro (no necesita compilador C), lo que simplifica el Docker.
- **Express + better-sqlite3**: el stack más conocido de Node; `better-sqlite3` es síncrono y simplifica el código.
- **Docker multi-etapa** en Java y Go: compilan en una imagen y ejecutan en una liviana.

## 3. Checklist de requisitos del profesor y cómo se cumplen

| Requisito | Cómo se cumple |
|---|---|
| 4 APIs en Python/Java/Go/JS, puertos 8000–8003 | Carpetas `users-api`, `auth-api`, `orders-api`, `products-api` |
| Users: crear, listar, por id, actualizar, eliminar | `POST/GET /users`, `GET/PUT/DELETE /users/{id}` |
| Auth: login, validar credenciales, válido/inválido, health | `POST /login` (200 válido / 401 inválido), `GET /health` |
| Orders: crear, listar, por id, actualizar estado, eliminar | `POST/GET /orders`, `GET/PUT/DELETE /orders/{id}` |
| Products: crear, listar, por id, actualizar, eliminar | `POST/GET /products`, `GET/PUT/DELETE /products/{id}` |
| Respuestas JSON | Todas las respuestas (incluidos errores) son JSON |
| SQLite independiente (`users.db`, `auth.db`, `orders.db`, `products.db`) | Un archivo por API, en su propio volumen |
| Crear BD y tablas automáticamente | `CREATE TABLE IF NOT EXISTS` al arrancar |
| Dockerfile independiente con imagen base, dependencias, copia, puerto y comando | Un Dockerfile por carpeta |
| Archivos de dependencias | `requirements.txt`, `pom.xml`, `go.mod`, `package.json` |
| `docker-compose.yml` con 4 servicios, builds, puertos y volúmenes | Incluido; 4 volúmenes con nombre, uno por servicio |
| Persistencia al detener/recrear contenedores | Volúmenes con nombre montados en `/data` |
| Sin comunicación entre APIs | Ninguna API llama a otra |
| README con instrucciones | Este archivo |

## 4. Construcción paso a paso (orden en VS Code)

**Prerrequisitos:** Docker Desktop (con Compose v2) y VS Code. Para ejecutar local sin Docker (opcional): Python 3.12, JDK 17 + Maven, Go 1.22, Node 20.

### Fase 1: estructura de carpetas
```bash
mkdir microservicios-sqlite && cd microservicios-sqlite
mkdir users-api auth-api orders-api products-api
mkdir -p auth-api/src/main/java
code .
```

### Fase 2: Users API (Python)
Crea `users-api/requirements.txt`, `users-api/app.py` (ver los archivos del proyecto).
```bash
cd users-api
python -m venv venv
# Windows: venv\Scripts\activate     Linux/Mac: source venv/bin/activate
pip install -r requirements.txt
python app.py          # http://localhost:8000
```

### Fase 3: Auth API (Java)
Crea `auth-api/pom.xml` y `auth-api/src/main/java/App.java`.
```bash
cd auth-api
mvn package -DskipTests
java -jar target/auth-api.jar     # http://localhost:8001
```
Usuarios de prueba (se crean solos en `auth.db`): `admin / admin123` y `user / user123`.

### Fase 4: Orders API (Go)
Crea `orders-api/go.mod` y `orders-api/main.go`.
```bash
cd orders-api
go mod tidy            # descarga el driver y genera go.sum
go run .               # http://localhost:8002
```

### Fase 5: Products API (JavaScript)
Crea `products-api/package.json` y `products-api/index.js`.
```bash
cd products-api
npm install
npm start              # http://localhost:8003
```

### Fase 6: Dockerfiles
Un `Dockerfile` por carpeta (ya incluidos). Construir una imagen individual (opcional):
```bash
docker build -t users-api ./users-api
docker build -t auth-api ./auth-api
docker build -t orders-api ./orders-api
docker build -t products-api ./products-api
```

### Fase 7: Docker Compose
`docker-compose.yml` en la raíz (ya incluido).
```bash
docker compose up -d --build     # construir y levantar los 4 servicios
docker compose ps                # estado de los contenedores
docker compose logs -f           # logs de todos (Ctrl+C para salir)
docker compose logs -f users-api # logs de un servicio
docker compose stop              # detener (conserva contenedores)
docker compose down              # detener y eliminar contenedores (conserva volúmenes)
docker compose up -d --force-recreate   # recrear contenedores
docker compose down -v           # ¡BORRA los volúmenes y los datos!
```

### Fase 8: pruebas
Ver secciones 5 y 6.

### Fase 9: validación final
Ver sección 9.

## 5. Endpoints, requests y responses (curl)

> **Windows:** usa **Git Bash**, WSL o Postman. En PowerShell/CMD las comillas simples de JSON fallan; si usas PowerShell, escribe `curl.exe` y reemplaza `-d '{"a":"b"}'` por `-d "{\"a\":\"b\"}"`.

### Users API (8000)
```bash
curl http://localhost:8000/health
curl -X POST http://localhost:8000/users -H "Content-Type: application/json" -d '{"name":"Ana","email":"ana@mail.com","password":"1234"}'
curl http://localhost:8000/users
curl http://localhost:8000/users/1
curl -X PUT http://localhost:8000/users/1 -H "Content-Type: application/json" -d '{"name":"Ana Maria"}'
curl -X DELETE http://localhost:8000/users/1
```
| Petición | Respuesta |
|---|---|
| POST `{"name":"Ana","email":"ana@mail.com","password":"1234"}` | `201` `{"id":1,"name":"Ana","email":"ana@mail.com"}` |
| GET /users | `200` `[{"id":1,"name":"Ana","email":"ana@mail.com"}]` |
| GET /users/1 | `200` `{"id":1,"name":"Ana","email":"ana@mail.com"}` |
| PUT `{"name":"Ana Maria"}` | `200` `{"id":1,"name":"Ana Maria","email":"ana@mail.com"}` |
| DELETE /users/1 | `200` `{"message":"Usuario eliminado"}` |
| GET /users/99 | `404` `{"error":"Usuario no encontrado"}` |
| POST con email repetido | `409` `{"error":"El email ya está registrado"}` |

### Auth API (8001)
```bash
curl http://localhost:8001/health
curl -X POST http://localhost:8001/login -H "Content-Type: application/json" -d '{"username":"admin","password":"admin123"}'
curl -X POST http://localhost:8001/login -H "Content-Type: application/json" -d '{"username":"admin","password":"mala"}'
curl http://localhost:8001/logs
```
| Petición | Respuesta |
|---|---|
| GET /health | `200` `{"status":"ok","service":"auth-api"}` |
| Login correcto | `200` `{"valid":true,"message":"Credenciales válidas","username":"admin"}` |
| Login incorrecto | `401` `{"valid":false,"message":"Credenciales inválidas"}` |
| Sin campos | `400` `{"error":"username y password son obligatorios"}` |
| GET /logs | `200` `[{"id":1,"username":"admin","success":true,"created_at":"2026-11-26 15:00:00"}, ...]` |

`auth.db` guarda las credenciales (tabla `credentials`) y el registro de intentos de login (tabla `auth_logs`). Auth **no** consulta la base de Users, porque no hay comunicación entre APIs.

### Orders API (8002)
```bash
curl http://localhost:8002/health
curl -X POST http://localhost:8002/orders -H "Content-Type: application/json" -d '{"product":"Laptop","quantity":2,"total":1800.50}'
curl http://localhost:8002/orders
curl http://localhost:8002/orders/1
curl -X PUT http://localhost:8002/orders/1 -H "Content-Type: application/json" -d '{"status":"enviado"}'
curl -X DELETE http://localhost:8002/orders/1
```
| Petición | Respuesta |
|---|---|
| POST | `201` `{"id":1,"product":"Laptop","quantity":2,"total":1800.5,"status":"pendiente","created_at":"2026-11-26 15:00:00"}` |
| GET /orders | `200` lista de pedidos |
| GET /orders/1 | `200` el pedido |
| PUT `{"status":"enviado"}` | `200` el pedido con `"status":"enviado"` |
| DELETE | `200` `{"message":"Pedido eliminado"}` |
| GET /orders/99 | `404` `{"error":"Pedido no encontrado"}` |

### Products API (8003)
```bash
curl http://localhost:8003/health
curl -X POST http://localhost:8003/products -H "Content-Type: application/json" -d '{"name":"Mouse","description":"Mouse USB","price":12.5,"stock":10}'
curl http://localhost:8003/products
curl http://localhost:8003/products/1
curl -X PUT http://localhost:8003/products/1 -H "Content-Type: application/json" -d '{"price":15,"stock":8}'
curl -X DELETE http://localhost:8003/products/1
```
| Petición | Respuesta |
|---|---|
| POST | `201` `{"id":1,"name":"Mouse","description":"Mouse USB","price":12.5,"stock":10}` |
| GET /products | `200` lista de productos |
| GET /products/1 | `200` el producto |
| PUT `{"price":15,"stock":8}` | `200` el producto actualizado |
| DELETE | `200` `{"message":"Producto eliminado"}` |
| GET /products/99 | `404` `{"error":"Producto no encontrado"}` |

## 6. Pruebas con Postman
1. **New → HTTP Request**, elige el método y escribe la URL (por ejemplo `http://localhost:8000/users`).
2. Para POST/PUT: pestaña **Body → raw → JSON** y pega el JSON de los ejemplos anteriores.
3. Pulsa **Send** y comprueba el código de estado y el JSON de respuesta.
4. Opcional: crea una colección con una carpeta por API (Users, Auth, Orders, Products) para la demostración.

## 7. Demostrar la persistencia
```bash
docker compose up -d --build
# 1) Crea datos en las 4 APIs (curl POST de la sección 5)
# 2) Verifica que existen
curl http://localhost:8000/users && curl http://localhost:8002/orders && curl http://localhost:8003/products && curl http://localhost:8001/logs

# 3) Prueba A: detener y volver a levantar
docker compose stop
docker compose start
curl http://localhost:8000/users          # los datos siguen

# 4) Prueba B: ELIMINAR los contenedores (los volúmenes se conservan)
docker compose down
docker compose up -d
curl http://localhost:8000/users          # los datos siguen

# 5) Prueba C: recrear forzosamente
docker compose up -d --force-recreate
curl http://localhost:8003/products       # los datos siguen

# 6) Ver los volúmenes
docker volume ls
# (Los nombres llevan el prefijo de la carpeta, p. ej. microservicios-sqlite_users_data)

# 7) Opcional: ver el archivo .db dentro del volumen
docker compose exec users-api ls -l /data
```
> Solo `docker compose down -v` borra los datos; **no lo uses antes de la demostración de persistencia**.

## 8. Errores comunes y solución

| Error | Causa | Solución |
|---|---|---|
| `port is already allocated` / `address already in use` | Otro proceso usa 8000–8003 (por ejemplo, la API corriendo local) | Detén el proceso local o cambia el puerto izquierdo en `docker-compose.yml` (`"9000:8000"`) |
| `Cannot connect to the Docker daemon` / `docker: command not found` | Docker Desktop apagado | Abre Docker Desktop y espera a que diga "running" |
| `curl: (7) Failed to connect` justo después de `up` | El contenedor aún arranca (Java tarda unos segundos) | Espera 5–10 s y revisa `docker compose logs -f` |
| En PowerShell: `Invalid JSON` o `Cannot bind parameter 'Headers'` | PowerShell trata `curl` como alias y las comillas | Usa `curl.exe`, Git Bash o Postman |
| Los datos desaparecieron | Se ejecutó `docker compose down -v` | No uses `-v`; recrea los datos de prueba |
| Go: `missing go.sum entry` (local) | Falta descargar dependencias | `go mod tidy` dentro de `orders-api` |
| Go: `pattern ... GET /orders: method not supported` | Go anterior a 1.22 | Instala Go 1.22+ (el Docker ya usa 1.22) |
| Java: `mvn: command not found` (local) | Maven no instalado | Instala Maven o usa solo Docker |
| Java: `no main manifest attribute` | `.jar` no generado por shade | Ejecuta `mvn clean package -DskipTests` y usa `target/auth-api.jar` |
| Node: error al instalar `better-sqlite3` (local) | No hay binario precompilado para tu versión de Node | Usa Node 20 LTS o ejecuta con Docker |
| `409 El email ya está registrado` | Email repetido en Users | Usa otro email |
| `error getting credentials` al construir | Problema de login de Docker Desktop | Reinicia Docker Desktop; si persiste, `docker logout` y reintenta |
| Cambié código y no se refleja | Imagen antigua | `docker compose up -d --build` |
| Ver errores de un servicio | — | `docker compose logs --tail=100 <servicio>` |

## 9. Checklist de validación antes de entregar

- [ ] `docker compose up -d --build` termina sin errores.
- [ ] `docker compose ps` muestra los 4 servicios en estado `running`.
- [ ] `/health` responde en 8000, 8001, 8002 y 8003.
- [ ] CRUD completo probado en Users, Orders y Products (crear, listar, por id, actualizar, eliminar).
- [ ] Login válido (200) e inválido (401) probado en Auth.
- [ ] Todas las respuestas son JSON.
- [ ] `docker compose logs` muestra logs de los servicios.
- [ ] Datos creados → `docker compose down` → `docker compose up -d` → los datos siguen.
- [ ] `docker volume ls` muestra los 4 volúmenes (`users_data`, `auth_data`, `orders_data`, `products_data`).
- [ ] Cada servicio monta solo su volumen (revisa `docker-compose.yml`).
- [ ] Ninguna API llama a otra.
- [ ] El repositorio contiene: 4 códigos fuente, 4 Dockerfile, `requirements.txt`, `pom.xml`, `go.mod`, `package.json`, `docker-compose.yml` y este README.
- [ ] Ensayaste la demostración: contenedores, puertos, endpoints, registro/consulta, persistencia, up/down.

## 10. Guion sugerido para la demostración
1. `docker compose up -d --build` → `docker compose ps`.
2. Abre las 4 URLs `/health` en el navegador.
3. Con Postman/curl: crea y consulta datos en cada API; actualiza y elimina uno.
4. Login válido e inválido en Auth; muestra `GET /logs`.
5. `docker compose down` → `docker compose up -d` → consulta de nuevo (persistencia).
6. `docker compose logs --tail=20` y `docker compose down`.

## 11. Verificación final contra el enunciado
Parte 1 (4 APIs, lenguajes, puertos, endpoints, JSON) ✔ · Parte 2 (SQLite independiente, tablas, CRUD, persistencia) ✔ · Parte 3 (Dockerfile con base, dependencias, copia, puerto, comando y `DB_PATH` para SQLite; archivos de dependencias) ✔ · Parte 4 (compose con 4 servicios, builds, puertos 8000–8003, 4 volúmenes exclusivos, up/down) ✔ · Parte 5 (validaciones 1–10, ver sección 9) ✔ · Entrega (código, inicialización de BD, Dockerfiles, dependencias, compose, volúmenes, README, demostración) ✔ · Sin comunicación entre APIs ✔.
