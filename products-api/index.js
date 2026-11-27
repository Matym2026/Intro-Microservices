const express = require("express");
const Database = require("better-sqlite3");
const fs = require("fs");
const path = require("path");

const DB_PATH = process.env.DB_PATH || "data/products.db";
fs.mkdirSync(path.dirname(DB_PATH), { recursive: true });


const db = new Database(DB_PATH);
db.exec(`CREATE TABLE IF NOT EXISTS products (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  price REAL NOT NULL,
  stock INTEGER NOT NULL DEFAULT 0)`);

const app = express();
app.use(express.json());

const find = (id) => db.prepare("SELECT * FROM products WHERE id = ?").get(id);

app.get("/health", (req, res) => res.json({ status: "ok", service: "products-api" }));

app.post("/products", (req, res) => {
  const { name, description = "", price, stock = 0 } = req.body;
  if (!name || typeof price !== "number") {
    return res.status(400).json({ error: "name y price (número) son obligatorios" });
  }
  const r = db.prepare("INSERT INTO products (name, description, price, stock) VALUES (?, ?, ?, ?)")
    .run(name, description, price, stock);
  res.status(201).json(find(r.lastInsertRowid));
});

app.get("/products", (req, res) => res.json(db.prepare("SELECT * FROM products").all()));

app.get("/products/:id", (req, res) => {
  const p = find(req.params.id);
  p ? res.json(p) : res.status(404).json({ error: "Producto no encontrado" });
});

app.put("/products/:id", (req, res) => {
  const p = find(req.params.id);
  if (!p) return res.status(404).json({ error: "Producto no encontrado" });
  const n = { ...p, ...req.body, id: p.id };
  db.prepare("UPDATE products SET name = ?, description = ?, price = ?, stock = ? WHERE id = ?")
    .run(n.name, n.description, n.price, n.stock, p.id);
  res.json(find(p.id));
});

app.delete("/products/:id", (req, res) => {
  const r = db.prepare("DELETE FROM products WHERE id = ?").run(req.params.id);
  r.changes ? res.json({ message: "Producto eliminado" })
            : res.status(404).json({ error: "Producto no encontrado" });
});


app.use((err, req, res, next) => res.status(400).json({ error: "JSON inválido" }));

app.listen(8003, "0.0.0.0", () => console.log("products-api escuchando en :8003"));
