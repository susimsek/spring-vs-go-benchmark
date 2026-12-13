package io.github.susimsek.todo.repository.specification;

import io.github.susimsek.todo.entity.Todo;
import java.util.UUID;
import lombok.experimental.UtilityClass;
import org.springframework.data.jpa.domain.Specification;

@UtilityClass
public class TodoSpecifications {

    public Specification<Todo> ownedBy(UUID userId) {
        return (root, query, builder) -> builder.equal(root.get("owner").get("id"), userId);
    }

    public Specification<Todo> completed(Boolean completed) {
        return completed == null
                ? Specification.unrestricted()
                : (root, query, builder) -> builder.equal(root.get("completed"), completed);
    }
}
