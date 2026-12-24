package vn.vnpt.edms.platform.storage;

import java.io.InputStream;
import java.net.URI;
import java.nio.file.Path;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.stereotype.Component;
import software.amazon.awssdk.auth.credentials.AwsBasicCredentials;
import software.amazon.awssdk.auth.credentials.StaticCredentialsProvider;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.s3.S3Client;

/** Kho tệp theo giao thức S3 chuẩn; đổi nhà cung cấp chỉ cần đổi cấu hình. */
@Component
@ConditionalOnProperty(name = "edms.storage.type", havingValue = "s3", matchIfMissing = true)
public class S3Storage implements FileStorage {
    private final S3Client s3;
    private final String bucket;

    public S3Storage(@Value("${edms.storage.s3-endpoint}") String endpoint, @Value("${edms.storage.s3-region}") String region,
                     @Value("${edms.storage.s3-bucket}") String bucket, @Value("${edms.storage.s3-access-key}") String accessKey,
                     @Value("${edms.storage.s3-secret-key}") String secretKey) {
        var builder = S3Client.builder().region(Region.of(region)).forcePathStyle(true)
            .credentialsProvider(StaticCredentialsProvider.create(AwsBasicCredentials.create(accessKey, secretKey)));
        if (!endpoint.isBlank()) builder.endpointOverride(URI.create(endpoint));
        this.s3 = builder.build();
        this.bucket = bucket;
    }

    @Override public void put(String key, Path file) { s3.putObject(r -> r.bucket(bucket).key(key), file); }
    @Override public InputStream open(String key) { return s3.getObject(r -> r.bucket(bucket).key(key)); }
    @Override public InputStream openRange(String key, long from, long length) {
        return s3.getObject(r -> r.bucket(bucket).key(key).range("bytes=" + from + "-" + (from + length - 1)));
    }
    @Override public long size(String key) { return s3.headObject(r -> r.bucket(bucket).key(key)).contentLength(); }
    @Override public void delete(String key) { s3.deleteObject(r -> r.bucket(bucket).key(key)); }
}
