package io.github.susimsek.todo.security;

import static org.junit.jupiter.api.Assertions.assertEquals;

import io.github.susimsek.todo.entity.User;
import java.util.List;
import java.util.UUID;
import org.junit.jupiter.api.Test;

class UserPrincipalTest {
    @Test
    void preservesSpringUserEqualityForTheSameUsername() {
        var user = new User();
        user.setId(UUID.randomUUID());
        user.setUsername("alice");
        user.setPasswordHash("hash");
        var principal = new UserPrincipal(user);
        var springUser =
                new org.springframework.security.core.userdetails.User("alice", "hash", List.of());
        assertEquals(springUser, principal);
        assertEquals(principal, springUser);
        assertEquals(springUser.hashCode(), principal.hashCode());
    }
}
