package vn.vnpt.edms.platform.storage;

import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.stereotype.Component;

/** Kho tệp trên đĩa, chỉ dùng cho phát triển và kiểm thử một máy. */
@Component
@ConditionalOnProperty(name = "edms.storage.type", havingValue = "local")
public class LocalStorage implements FileStorage {
    private final Path root;

    public LocalStorage(@Value("${edms.storage.path}") String path) { this.root = Path.of(path, "objects").toAbsolutePath().normalize(); }

    private Path at(String key) {
        Path p = root.resolve(key).normalize();
        if (!p.startsWith(root)) throw new IllegalArgumentException("Khoá tệp không hợp lệ");
        return p;
    }

    @Override public void put(String key, Path file) throws IOException {
        Path target = at(key);
        Files.createDirectories(target.getParent());
        Path tmp = Files.createTempFile(target.getParent(), "ghi", ".tmp");
        Files.copy(file, tmp, StandardCopyOption.REPLACE_EXISTING);
        Files.move(tmp, target, StandardCopyOption.ATOMIC_MOVE);
    }
    @Override public InputStream open(String key) throws IOException { return Files.newInputStream(at(key)); }
    @Override public InputStream openRange(String key, long from, long length) throws IOException {
        InputStream in = open(key);
        in.skipNBytes(from);
        return new LimitedInputStream(in, length);
    }
    @Override public long size(String key) throws IOException { return Files.size(at(key)); }
    @Override public void delete(String key) throws IOException { Files.deleteIfExists(at(key)); }
}
