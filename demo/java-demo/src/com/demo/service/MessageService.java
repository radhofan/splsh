package com.demo.service;

import com.demo.model.Response;

public class MessageService {
    public Response getGreeting() {
        return new Response("200 OK", "Java Backend Service running via project-local Java 21 JDK!");
    }
}
