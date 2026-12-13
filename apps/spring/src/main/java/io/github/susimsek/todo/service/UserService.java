package io.github.susimsek.todo.service;

import io.github.susimsek.todo.dto.UserSummary;
import io.github.susimsek.todo.repository.UserRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@RequiredArgsConstructor
@Transactional(readOnly = true)
public class UserService {

    private final UserRepository users;

    public Page<UserSummary> findUsers(Pageable pageable) {
        return users.findAllByOrderByIdAsc(pageable);
    }
}
