import io.javalin.Javalin;

import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

public class App {
    static final String DB = System.getenv().getOrDefault("DB_PATH", "data/auth.db");

    static Connection conn() throws SQLException {
        return DriverManager.getConnection("jdbc:sqlite:" + DB);
    }

    public static void main(String[] args) throws Exception {
        
        Path dir = Paths.get(DB).toAbsolutePath().getParent();
        Files.createDirectories(dir);
        try (Connection c = conn(); Statement s = c.createStatement()) {
            s.execute("CREATE TABLE IF NOT EXISTS credentials (username TEXT PRIMARY KEY, password TEXT NOT NULL)");
            s.execute("CREATE TABLE IF NOT EXISTS auth_logs (id INTEGER PRIMARY KEY AUTOINCREMENT, "
                    + "username TEXT, success INTEGER, created_at TEXT DEFAULT CURRENT_TIMESTAMP)");
            
            s.execute("INSERT OR IGNORE INTO credentials VALUES ('admin','admin123'), ('user','user123')");
        }

        Javalin app = Javalin.create().start("0.0.0.0", 8001);

        
        app.get("/health", ctx -> ctx.json(Map.of("status", "ok", "service", "auth-api")));

       
        app.post("/login", ctx -> {
            Map<?, ?> body = ctx.bodyAsClass(Map.class);
            Object u = body.get("username");
            Object p = body.get("password");
            if (u == null || p == null) {
                ctx.status(400).json(Map.of("error", "username y password son obligatorios"));
                return;
            }
            boolean valid;
            try (Connection c = conn();
                 PreparedStatement ps = c.prepareStatement(
                         "SELECT 1 FROM credentials WHERE username = ? AND password = ?")) {
                ps.setString(1, u.toString());
                ps.setString(2, p.toString());
                valid = ps.executeQuery().next();
            }
            try (Connection c = conn();
                 PreparedStatement ps = c.prepareStatement(
                         "INSERT INTO auth_logs (username, success) VALUES (?, ?)")) {
                ps.setString(1, u.toString());
                ps.setInt(2, valid ? 1 : 0);
                ps.executeUpdate();
            }
            if (valid) {
                ctx.json(Map.of("valid", true, "message", "Credenciales válidas", "username", u.toString()));
            } else {
                ctx.status(401).json(Map.of("valid", false, "message", "Credenciales inválidas"));
            }
        });

        
        app.get("/logs", ctx -> {
            List<Map<String, Object>> logs = new ArrayList<>();
            try (Connection c = conn();
                 Statement s = c.createStatement();
                 ResultSet rs = s.executeQuery("SELECT id, username, success, created_at FROM auth_logs ORDER BY id")) {
                while (rs.next()) {
                    Map<String, Object> row = new LinkedHashMap<>();
                    row.put("id", rs.getInt("id"));
                    row.put("username", rs.getString("username"));
                    row.put("success", rs.getInt("success") == 1);
                    row.put("created_at", rs.getString("created_at"));
                    logs.add(row);
                }
            }
            ctx.json(logs);
        });
    }
}
