package tsutils

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	//go:embed testcode/typescript.ts
	typeScriptCode []byte
)

func TestGetTypeScriptTypes(t *testing.T) {
	expected := []string{
		"type UserID = string | number;",
		`interface User<T> {
    id: UserID;
    data: T;
}`,
		`enum Role {
    Admin = "admin",
    User = "user",
}`,
		`class UserService<T> {
    private cache: Map<UserID, User<T>>;

    constructor(cache: Map<UserID, User<T>>) {
        this.cache = cache;
    }

    public find(id: UserID): User<T> | undefined {
        return this.cache.get(id);
    }
}`,
	}

	resultChan := make(chan Result)
	go getTypeScriptTypes(resultChan, typeScriptCode)

	got := <-resultChan

	require.NoError(t, got.Err)
	assert.Equal(t, expected, got.Results)
}

func TestGetTypeScriptFuncs(t *testing.T) {
	expected := []string{
		"constructor(cache: Map<UserID, User<T>>)",
		"public function find(id: UserID): User<T> | undefined",
		"function mapUser<T, R>(user: User<T>, mapper: (value: T) => R): User<R>",
	}

	resultChan := make(chan Result)
	go getTypeScriptFuncs(resultChan, typeScriptCode)

	got := <-resultChan

	require.NoError(t, got.Err)
	assert.Equal(t, expected, got.Results)
}
