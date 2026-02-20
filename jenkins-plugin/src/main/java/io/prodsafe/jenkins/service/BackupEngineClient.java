package io.prodsafe.jenkins.service;

import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

public class BackupEngineClient {

    private static final String BASE_URL = "http://host.docker.internal:18999/api/v1";

    private String call(String method, String path) throws Exception {
        URL url = new URL(BASE_URL + path);
        HttpURLConnection conn = (HttpURLConnection) url.openConnection();
        conn.setRequestMethod(method);
        conn.setConnectTimeout(3000);
        conn.setReadTimeout(5000);

        conn.connect();

        try (InputStream is = conn.getInputStream()) {
            return new String(is.readAllBytes(), StandardCharsets.UTF_8);
        }
    }

    public String startBackup() throws Exception {
        return call("POST", "/backup/run");
    }

    public String getStatus() throws Exception {
        return call("GET", "/backup/status");
    }
}