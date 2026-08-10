package com.demo.model;

public class Response {
    private final String status;
    private final String message;

    public Response(String status, String message) {
        this.status = status;
        this.message = message;
    }

    @Override
    public String toString() {
        return "Response{status='" + status + "', message='" + message + "'}";
    }
}
