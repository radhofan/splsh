package com.demo;

import com.demo.service.MessageService;

public class Application {
    public static void main(String[] args) {
        System.out.println("=================================================");
        System.out.println(" Splsh Java Backend Demo Application");
        System.out.println("=================================================");
        System.out.println("Java Version: " + System.getProperty("java.version"));
        System.out.println("JAVA_HOME:    " + System.getenv("JAVA_HOME"));
        
        MessageService service = new MessageService();
        System.out.println("Service Output: " + service.getGreeting());
        System.out.println("=================================================");
    }
}
