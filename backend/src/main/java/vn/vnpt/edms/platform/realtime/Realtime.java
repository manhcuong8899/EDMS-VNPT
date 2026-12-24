package vn.vnpt.edms.platform.realtime;

import java.io.IOException;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.function.Predicate;
import org.springframework.context.SmartLifecycle;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;
import org.postgresql.PGConnection;
import org.slf4j.LoggerFactory;
import tools.jackson.databind.ObjectMapper;
import vn.vnpt.edms.shared.CurrentUser;

/**
 * Báo sự kiện tức thời qua SSE. Sự kiện đi qua NOTIFY của PostgreSQL nên mọi máy chủ ứng dụng đều nhận được.
 * Sự kiện chỉ mang mã đối tượng, không mang nội dung; trình duyệt tải lại dữ liệu theo đúng quyền.
 */
@Component
public class Realtime implements SmartLifecycle {
    public record Event(String type, Long userId, Long documentId, boolean internalOnly) {}
    private record Client(long userId, boolean partner, Long documentId, SseEmitter emitter) {}

    private final Set<Client> clients = ConcurrentHashMap.newKeySet();
    private final JdbcClient db;
    private final javax.sql.DataSource dataSource;
    private final ObjectMapper json;
    private volatile boolean running;

    public Realtime(JdbcClient db, javax.sql.DataSource dataSource, ObjectMapper json) {
        this.db = db;
        this.dataSource = dataSource;
        this.json = json;
    }

    /** Gọi trong giao dịch: PostgreSQL chỉ phát sự kiện khi giao dịch thành công. */
    public void publish(Event e) {
        db.sql("select pg_notify('edms', ?)").param(json.writeValueAsString(e)).query((rs, i) -> 1).list();
    }

    public SseEmitter connect(CurrentUser user, Long documentId) {
        SseEmitter emitter = new SseEmitter(0L);
        Client c = new Client(user.id(), user.partner(), documentId, emitter);
        emitter.onCompletion(() -> clients.remove(c));
        emitter.onTimeout(() -> clients.remove(c));
        emitter.onError(e -> clients.remove(c));
        clients.add(c);
        send(c, "ready", Map.of());
        return emitter;
    }

    private void send(Client c, String type, Object data) {
        try {
            synchronized (c.emitter()) {
                c.emitter().send(SseEmitter.event().name(type).data(data));
            }
        } catch (IOException | IllegalStateException e) {
            clients.remove(c);
        }
    }

    void dispatch(Event e) {
        Predicate<Client> target = e.userId() != null
            ? c -> c.userId() == e.userId()
            : c -> e.documentId() != null && e.documentId().equals(c.documentId()) && !(e.internalOnly() && c.partner());
        clients.stream().filter(target).forEach(c -> send(c, e.type(), e.documentId() == null ? Map.of() : Map.of("documentId", e.documentId())));
    }

    @Scheduled(fixedDelay = 20_000)
    void keepAlive() { clients.forEach(c -> send(c, "ping", Map.of())); }

    @Override public void start() {
        running = true;
        Thread.ofPlatform().daemon().name("edms-su-kien").start(this::listen);
    }

    private void listen() {
        while (running) {
            try (var con = dataSource.getConnection(); var st = con.createStatement()) {
                st.execute("listen edms");
                PGConnection pg = con.unwrap(PGConnection.class);
                while (running) {
                    var list = pg.getNotifications(1000);
                    if (list != null) for (var n : list) dispatch(json.readValue(n.getParameter(), Event.class));
                }
                st.execute("unlisten edms");
            } catch (Exception e) {
                if (!running) return;
                LoggerFactory.getLogger(getClass()).warn("Mất kết nối nhận sự kiện, sẽ nối lại: {}", e.getMessage());
                try {
                    Thread.sleep(2000);
                } catch (InterruptedException ie) {
                    return;
                }
            }
        }
    }

    @Override public void stop() {
        running = false;
        clients.forEach(c -> c.emitter().complete());
    }

    @Override public boolean isRunning() { return running; }
}
