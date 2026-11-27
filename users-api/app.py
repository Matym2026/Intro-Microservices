import os
import sqlite3
from flask import Flask, request, jsonify

DB_PATH = os.getenv("DB_PATH", "data/users.db")
os.makedirs(os.path.dirname(DB_PATH) or ".", exist_ok=True)
app = Flask(__name__)


def q(sql, args=()):
    """Ejecuta una consulta y devuelve (filas, ultimo_id, filas_afectadas)."""
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row
    try:
        cur = conn.execute(sql, args)
        rows = [dict(r) for r in cur.fetchall()]
        conn.commit()
        return rows, cur.lastrowid, cur.rowcount
    finally:
        conn.close()



q("""CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL)""")

PUBLIC = "id, name, email"  


def get_user(uid):
    rows, _, _ = q(f"SELECT {PUBLIC} FROM users WHERE id = ?", (uid,))
    return rows[0] if rows else None


@app.get("/health")
def health():
    return jsonify(status="ok", service="users-api")


@app.post("/users")
def create_user():
    d = request.get_json(silent=True) or {}
    if not all(d.get(k) for k in ("name", "email", "password")):
        return jsonify(error="name, email y password son obligatorios"), 400
    try:
        _, uid, _ = q("INSERT INTO users (name, email, password) VALUES (?, ?, ?)",
                      (d["name"], d["email"], d["password"]))
    except sqlite3.IntegrityError:
        return jsonify(error="El email ya está registrado"), 409
    return jsonify(get_user(uid)), 201


@app.get("/users")
def list_users():
    rows, _, _ = q(f"SELECT {PUBLIC} FROM users")
    return jsonify(rows)


@app.get("/users/<int:uid>")
def read_user(uid):
    u = get_user(uid)
    return (jsonify(u), 200) if u else (jsonify(error="Usuario no encontrado"), 404)


@app.put("/users/<int:uid>")
def update_user(uid):
    d = request.get_json(silent=True) or {}
    try:
        _, _, n = q("""UPDATE users SET name = COALESCE(?, name),
                       email = COALESCE(?, email),
                       password = COALESCE(?, password) WHERE id = ?""",
                    (d.get("name"), d.get("email"), d.get("password"), uid))
    except sqlite3.IntegrityError:
        return jsonify(error="El email ya está registrado"), 409
    if n == 0:
        return jsonify(error="Usuario no encontrado"), 404
    return jsonify(get_user(uid))


@app.delete("/users/<int:uid>")
def delete_user(uid):
    _, _, n = q("DELETE FROM users WHERE id = ?", (uid,))
    if n == 0:
        return jsonify(error="Usuario no encontrado"), 404
    return jsonify(message="Usuario eliminado")


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8000)
