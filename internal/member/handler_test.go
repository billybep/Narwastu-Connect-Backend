package member

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

type mockMemberService struct {
	all       []Member
	paginated []Member
	total     int64
	gotPage   int
	gotLimit  int
}

func (m *mockMemberService) GetWeeklyBirthdays() ([]Member, error) { return nil, nil }
func (m *mockMemberService) CreateMember(member *Member) error   { return nil }
func (m *mockMemberService) GetAllMembers() ([]Member, error)      { return m.all, nil }
func (m *mockMemberService) GetMembersPaginated(page, limit int) ([]Member, int64, error) {
	m.gotPage = page
	m.gotLimit = limit
	return m.paginated, m.total, nil
}
func (m *mockMemberService) GetMemberByID(id uint) (*Member, error)               { return nil, nil }
func (m *mockMemberService) UpdateMember(id uint, data *Member) (*Member, error)  { return nil, nil }
func (m *mockMemberService) DeleteMember(id uint) error                           { return nil }
func (m *mockMemberService) UpdateMemberAvatar(memberID uint, avatarURL string) error {
	return nil
}

func TestGetMembersOptInPaginationContract(t *testing.T) {
	svc := &mockMemberService{
		all: []Member{
			{ID: 1, FullName: "Alice", Site: Site{Name: "Pusat"}, IsActive: true},
			{ID: 2, FullName: "Bob", Site: Site{Name: "Timur"}, IsActive: true},
			{ID: 3, FullName: "Charlie", Site: Site{Name: "Barat"}, IsActive: true},
		},
		paginated: []Member{
			{ID: 2, FullName: "Bob", Site: Site{Name: "Timur"}, IsActive: true},
		},
		total: 3,
	}
	h := NewHandler(svc, nil)
	e := echo.New()

	t.Run("default request returns v1 raw JSON array", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/members", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		if err := h.GetMembers(c); err != nil {
			t.Fatalf("GetMembers error: %v", err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}

		var arr []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &arr); err != nil {
			t.Fatalf("expected raw JSON array, got error %v (body=%s)", err, rec.Body.String())
		}
		if len(arr) != 3 || arr[0]["fullName"] != "Alice" {
			t.Fatalf("unexpected array response: %+v", arr)
		}
	})

	t.Run("opt-in ?page=2&limit=1 returns paginated envelope", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/members?page=2&limit=1", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		if err := h.GetMembers(c); err != nil {
			t.Fatalf("GetMembers error: %v", err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if svc.gotPage != 2 || svc.gotLimit != 1 {
			t.Fatalf("service received page=%d limit=%d, want 2 and 1", svc.gotPage, svc.gotLimit)
		}

		var body struct {
			Data []map[string]any `json:"data"`
			Meta struct {
				Page       int   `json:"page"`
				Limit      int   `json:"limit"`
				Total      int64 `json:"total"`
				TotalPages int64 `json:"total_pages"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("expected paginated envelope, got error %v (body=%s)", err, rec.Body.String())
		}
		if len(body.Data) != 1 || body.Data[0]["fullName"] != "Bob" {
			t.Fatalf("unexpected data: %+v", body.Data)
		}
		if body.Meta.Page != 2 || body.Meta.Limit != 1 || body.Meta.Total != 3 || body.Meta.TotalPages != 3 {
			t.Fatalf("unexpected meta: %+v", body.Meta)
		}
	})
}
