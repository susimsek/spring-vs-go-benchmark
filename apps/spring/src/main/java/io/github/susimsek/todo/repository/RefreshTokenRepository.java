package io.github.susimsek.todo.repository;

import io.github.susimsek.todo.entity.RefreshToken;
import java.time.Instant;
import java.util.Optional;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;

public interface RefreshTokenRepository extends JpaRepository<RefreshToken, String> {
    Optional<RefreshToken> findByTokenHashAndExpiresAtAfter(String hash, Instant now);

    @Modifying
    @Query(
            value =
                    """
                    update refresh_token set token_hash = :newHash, created_at = :now, expires_at = :expiresAt
                    where token_hash = :oldHash and expires_at > :now
                    """,
            nativeQuery = true)
    int rotate(String oldHash, String newHash, Instant now, Instant expiresAt);

    @Modifying
    @Query("delete from RefreshToken token where token.tokenHash = :hash")
    int deleteByTokenHash(String hash);

    @Modifying
    @Query("delete from RefreshToken token where token.expiresAt <= :now")
    int deleteExpired(Instant now);
}
