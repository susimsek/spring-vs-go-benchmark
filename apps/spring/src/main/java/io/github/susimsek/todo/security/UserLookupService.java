package io.github.susimsek.todo.security;

import io.github.susimsek.todo.repository.UserRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.security.core.userdetails.UsernameNotFoundException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@RequiredArgsConstructor
public class UserLookupService {
    private final UserRepository users;

    @Cacheable(cacheNames = "users", sync = true)
    @Transactional(readOnly = true)
    public UserPrincipal findByUsername(String username) {
        var user =
                users.findByUsername(username)
                        .orElseThrow(
                                () ->
                                        new UsernameNotFoundException(
                                                "Invalid username or password"));
        return new UserPrincipal(user);
    }
}
