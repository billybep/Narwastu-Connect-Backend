package admin

import (
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

type mockAdminRepo struct {
	admins map[string]*Admin
	list   []Admin
}

func newMockAdminRepo() *mockAdminRepo {
	return &mockAdminRepo{admins: make(map[string]*Admin)}
}

func (m *mockAdminRepo) GetByID(id uint) (*Admin, error) {
	for _, a := range m.admins {
		if a.ID == id {
			return a, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockAdminRepo) FindByEmail(email string) (*Admin, error) {
	a, ok := m.admins[email]
	if !ok {
		return nil, errors.New("not found")
	}
	return a, nil
}

func (m *mockAdminRepo) Create(admin *Admin) error {
	admin.ID = uint(len(m.admins) + 1)
	m.admins[admin.Email] = admin
	m.list = append(m.list, *admin)
	return nil
}

func (m *mockAdminRepo) GetAll() ([]Admin, error) {
	return m.list, nil
}

func (m *mockAdminRepo) Delete(id uint) error {
	return nil
}

func TestAdminServiceLogin(t *testing.T) {
	repo := newMockAdminRepo()
	hash, err := bcrypt.GenerateFromPassword([]byte("SecretPass#2026"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt hash: %v", err)
	}
	_ = repo.Create(&Admin{
		Name:     "SysAdmin",
		Email:    "sys@narwastu.org",
		Password: string(hash),
		Role:     RoleSystemAdmin,
	})

	svc := NewService(repo)

	t.Run("valid credentials", func(t *testing.T) {
		a, err := svc.Login("sys@narwastu.org", "SecretPass#2026")
		if err != nil {
			t.Fatalf("Login unexpected error: %v", err)
		}
		if a.Email != "sys@narwastu.org" || a.Role != RoleSystemAdmin {
			t.Fatalf("unexpected admin: %+v", a)
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		if _, err := svc.Login("sys@narwastu.org", "wrong"); err == nil {
			t.Fatal("expected error for wrong password")
		}
	})

	t.Run("unknown email", func(t *testing.T) {
		if _, err := svc.Login("missing@narwastu.org", "SecretPass#2026"); err == nil {
			t.Fatal("expected error for unknown email")
		}
	})
}

func TestAdminServiceCreateAndGetAll(t *testing.T) {
	repo := newMockAdminRepo()
	svc := NewService(repo)

	sysCreator := &Admin{ID: 1, Role: RoleSystemAdmin}
	normalCreator := &Admin{ID: 2, Role: RoleAdmin}

	t.Run("non-system_administrator rejected", func(t *testing.T) {
		_, err := svc.CreateAdmin(CreateAdminInput{
			Name:     "New Admin",
			Email:    "new@narwastu.org",
			Password: "StrongPassword#1",
			Role:     RoleAdmin,
		}, normalCreator)
		if err == nil {
			t.Fatal("expected unauthorized error for non-system_administrator")
		}
	})

	t.Run("system_administrator creates admin with bcrypt hash", func(t *testing.T) {
		created, err := svc.CreateAdmin(CreateAdminInput{
			Name:     "New Admin",
			Phone:    "08123456789",
			Email:    "new@narwastu.org",
			Password: "StrongPassword#1",
			Role:     RoleAdmin,
		}, sysCreator)
		if err != nil {
			t.Fatalf("CreateAdmin unexpected error: %v", err)
		}
		if created.Password == "StrongPassword#1" {
			t.Fatal("expected password to be hashed, got plaintext")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(created.Password), []byte("StrongPassword#1")); err != nil {
			t.Fatalf("stored hash does not match input password: %v", err)
		}
	})

	t.Run("duplicate email rejected", func(t *testing.T) {
		_, err := svc.CreateAdmin(CreateAdminInput{
			Name:     "Duplicate",
			Email:    "new@narwastu.org",
			Password: "StrongPassword#1",
			Role:     RoleAdmin,
		}, sysCreator)
		if err == nil {
			t.Fatal("expected duplicate email error")
		}
	})

	t.Run("GetAllAdmins returns created admins", func(t *testing.T) {
		all, err := svc.GetAllAdmins()
		if err != nil {
			t.Fatalf("GetAllAdmins error: %v", err)
		}
		if len(all) != 1 || all[0].Email != "new@narwastu.org" {
			t.Fatalf("unexpected GetAllAdmins result: %+v", all)
		}
	})
}
