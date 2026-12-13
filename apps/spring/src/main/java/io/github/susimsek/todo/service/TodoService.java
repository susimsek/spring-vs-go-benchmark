package io.github.susimsek.todo.service;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.TodoResponse;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.entity.Todo;
import io.github.susimsek.todo.exception.TodoNotFoundException;
import io.github.susimsek.todo.mapper.TodoMapper;
import io.github.susimsek.todo.repository.TodoRepository;
import io.github.susimsek.todo.repository.UserRepository;
import io.github.susimsek.todo.repository.specification.TodoSpecifications;
import java.util.UUID;
import lombok.RequiredArgsConstructor;
import org.springframework.cache.annotation.CacheEvict;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@RequiredArgsConstructor
public class TodoService {

    private final TodoRepository todoRepository;
    private final UserRepository userRepository;
    private final TodoMapper todoMapper;

    @Transactional(readOnly = true)
    public Page<TodoResponse> findPage(UUID userId, Pageable pageable, Boolean completed) {
        return todoRepository.findBy(
                TodoSpecifications.ownedBy(userId).and(TodoSpecifications.completed(completed)),
                query -> query.as(TodoResponse.class).page(pageable));
    }

    @Transactional
    public TodoResponse create(UUID userId, CreateTodoRequest request) {
        Todo todo = new Todo();
        todo.setOwner(userRepository.getReferenceById(userId));
        todo.setTitle(request.title());
        todo.setCompleted(request.completed());
        return todoMapper.toResponse(todoRepository.save(todo));
    }

    @Transactional(readOnly = true)
    @Cacheable(cacheNames = "todos", key = "{#p0, #p1}", sync = true)
    public TodoResponse findById(UUID userId, long todoId) {
        return todoMapper.toResponse(ownedTodo(userId, todoId));
    }

    @Transactional
    @CacheEvict(cacheNames = "todos", key = "{#p0, #p1}")
    public TodoResponse update(UUID userId, long todoId, UpdateTodoRequest request) {
        Todo todo = ownedTodo(userId, todoId);
        todo.setTitle(request.title());
        todo.setCompleted(request.completed());
        todoRepository.flush();
        return todoMapper.toResponse(todo);
    }

    @Transactional
    @CacheEvict(cacheNames = "todos", key = "{#p0, #p1}")
    public TodoResponse patch(UUID userId, long todoId, PatchTodoRequest request) {
        Todo todo = ownedTodo(userId, todoId);
        todoMapper.applyPatch(request, todo);

        // Flush the managed update so auditing sets updatedAt before mapping
        // the response. This keeps the PATCH query path at SELECT + UPDATE.
        todoRepository.flush();
        return todoMapper.toResponse(todo);
    }

    @Transactional
    @CacheEvict(cacheNames = "todos", key = "{#p0, #p1}")
    public void delete(UUID userId, long todoId) {
        if (todoRepository.deleteOwned(todoId, userId) == 0) {
            throw new TodoNotFoundException();
        }
    }

    private Todo ownedTodo(UUID userId, long todoId) {
        return todoRepository
                .findByIdAndOwner_Id(todoId, userId)
                .orElseThrow(TodoNotFoundException::new);
    }
}
