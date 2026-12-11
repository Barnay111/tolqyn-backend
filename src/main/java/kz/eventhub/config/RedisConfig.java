package kz.eventhub.config;

import org.springframework.boot.autoconfigure.cache.RedisCacheManagerBuilderCustomizer;
import org.springframework.cache.annotation.EnableCaching;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.data.redis.cache.RedisCacheConfiguration;
import org.springframework.data.redis.serializer.GenericJackson2JsonRedisSerializer;
import org.springframework.data.redis.serializer.RedisSerializationContext;

import java.time.Duration;

@Configuration
@EnableCaching
public class RedisConfig {

    @Bean
    public RedisCacheConfiguration cacheConfiguration() {
        return RedisCacheConfiguration.defaultCacheConfig()
                .entryTtl(Duration.ofMinutes(30))
                .disableCachingNullValues()
                .serializeValuesWith(RedisSerializationContext.SerializationPair.fromSerializer(new GenericJackson2JsonRedisSerializer()));
    }

    @Bean
    public RedisCacheManagerBuilderCustomizer redisCacheManagerBuilderCustomizer(RedisCacheConfiguration cacheConfiguration) {
        // Derive per-cache settings from the JSON-serializing base config. Starting from
        // defaultCacheConfig() here would fall back to JDK serialization, which fails on the
        // (non-Serializable) record DTOs: GET /categories etc. returned 500 with Redis enabled.
        return (builder) -> builder
                .withCacheConfiguration("cities", cacheConfiguration.entryTtl(Duration.ofHours(1)))
                .withCacheConfiguration("categories", cacheConfiguration.entryTtl(Duration.ofHours(1)))
                .withCacheConfiguration("tags", cacheConfiguration.entryTtl(Duration.ofHours(1)))
                .withCacheConfiguration("events", cacheConfiguration.entryTtl(Duration.ofMinutes(5)));
    }
}
