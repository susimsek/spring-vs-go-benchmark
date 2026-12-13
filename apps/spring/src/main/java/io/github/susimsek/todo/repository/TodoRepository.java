package io.github.susimsek.todo.repository;

import io.github.susimsek.todo.entity.Todo;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.JpaSpecificationExecutor;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

public interface TodoRepository extends JpaRepository<Todo, Long>, JpaSpecificationExecutor<Todo> {

    // The underscore explicitly separates the nested Spring Data property path.
    @SuppressWarnings("checkstyle:MethodName")
    Optional<Todo> findByIdAndOwner_Id(long todoId, UUID ownerId);

    @Modifying(flushAutomatically = true, clearAutomatically = true)
    @Query("delete from Todo todo where todo.id = :todoId and todo.owner.id = :ownerId")
    int deleteOwned(@Param("todoId") long todoId, @Param("ownerId") UUID ownerId);
}
