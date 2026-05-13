export type UserID = string | number;

interface User<T> {
    id: UserID;
    data: T;
}

enum Role {
    Admin = "admin",
    User = "user",
}

class UserService<T> {
    private cache: Map<UserID, User<T>>;

    constructor(cache: Map<UserID, User<T>>) {
        this.cache = cache;
    }

    public find(id: UserID): User<T> | undefined {
        return this.cache.get(id);
    }
}

export function mapUser<T, R>(user: User<T>, mapper: (value: T) => R): User<R> {
    return {
        id: user.id,
        data: mapper(user.data),
    };
}
