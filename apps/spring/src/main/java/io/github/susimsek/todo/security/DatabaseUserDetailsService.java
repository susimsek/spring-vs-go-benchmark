package io.github.susimsek.todo.security;

import lombok.RequiredArgsConstructor;
import org.springframework.security.core.userdetails.UserDetails;
import org.springframework.security.core.userdetails.UserDetailsService;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class DatabaseUserDetailsService implements UserDetailsService {

    private final UserLookupService users;

    @Override
    public UserDetails loadUserByUsername(String username) {
        return new UserPrincipal(users.findByUsername(username));
    }
}
