package kz.eventhub.user;

public enum UserStatus {
    ACTIVE,
    BLOCKED,
    /** Аккаунт удалён по запросу пользователя; персональные данные обезличены. */
    DELETED
}
