package ps

// User is a record a store answers with. An authentication returns the whole
// record: a key to store, a name to print.
//
// The two methods are the spellings a record already has elsewhere. GetID
// answers as a table's model answers; a user reaching a column reads like any
// other row. String answers a string context: `echo $user` prints the username;
// `string` parameters accept the value as it stands
// (internal/phpval.GoString takes a fmt.Stringer).
type User interface {
	GetID() string
	String() string
}

// user is the record a store answers with when it holds no key.
type authUser struct {
	username string
	id       string
}

func newUser(username string) authUser {
	return authUser{username: username, id: ULIDFrom(username)}
}

func (u authUser) GetID() string { return u.id }

func (u authUser) String() string { return u.username }

var _ User = authUser{}
