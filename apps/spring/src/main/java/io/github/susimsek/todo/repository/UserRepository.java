package io.github.susimsek.todo.repository;

import io.github.susimsek.todo.dto.UserSummary;
import io.github.susimsek.todo.entity.User;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.EntityGraph;
import org.springframework.data.jpa.repository.JpaRepository;

public interface UserRepository extends JpaRepository<User, UUID> {

    @EntityGraph(attributePaths = "authorities")
    Optional<User> findByUsername(String username);

    @EntityGraph(attributePaths = "authorities")
    Optional<User> findWithAuthoritiesById(UUID id);

    Page<UserSummary> findAllByOrderByIdAsc(Pageable pageable);
}
