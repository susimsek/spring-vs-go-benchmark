package io.github.susimsek.todo.exception;

public final class TodoNotFoundException extends RuntimeException {

    public TodoNotFoundException() {
        super("Todo not found");
    }
}
