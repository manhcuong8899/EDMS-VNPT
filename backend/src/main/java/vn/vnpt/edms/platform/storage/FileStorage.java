package vn.vnpt.edms.platform.storage;

import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Path;

/** Cổng lưu trữ tệp. Nghiệp vụ không biết kho phía sau là gì. */
public interface FileStorage {
    void put(String key, Path file) throws IOException;
    InputStream open(String key) throws IOException;
    InputStream openRange(String key, long from, long length) throws IOException;
    long size(String key) throws IOException;
    void delete(String key) throws IOException;
}
