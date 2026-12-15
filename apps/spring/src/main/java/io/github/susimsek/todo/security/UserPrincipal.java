package io.github.susimsek.todo.security;

import io.github.susimsek.todo.entity.User;
import java.util.UUID;
import org.springframework.security.core.authority.SimpleGrantedAuthority;

// Preserve Spring Security User's username-based equality, including symmetry with User.
@SuppressWarnings("java:S2160")
public final class UserPrincipal extends org.springframework.security.core.userdetails.User {

    private final UUID id;

    public UserPrincipal(User user) {
        super(
                user.getUsername(),
                user.getPasswordHash(),
                user.getAuthorities().stream()
                        .map(authority -> new SimpleGrantedAuthority(authority.getName()))
                        .toList());
        this.id = user.getId();
    }

    public UserPrincipal(UserPrincipal user) {
        super(user.getUsername(), user.getPassword(), user.getAuthorities());
        this.id = user.id;
    }

    public UUID id() {
        return id;
    }
}
