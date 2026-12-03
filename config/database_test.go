package config

import "testing"

func TestBuildDSN_LocalFallback(t *testing.T) {
	t.Setenv("MYSQL_URL", "")
	t.Setenv("MYSQLHOST", "")

	got := buildDSN()
	want := "root:@tcp(127.0.0.1:3306)/earsip_rsa?charset=utf8mb4&parseTime=True&loc=Local"
	if got != want {
		t.Errorf("Expected %q, got %q", want, got)
	}
}

func TestBuildDSN_FromMySQLURL(t *testing.T) {
	t.Setenv("MYSQL_URL", "mysql://root:secret123@mysql.railway.internal:3306/railway")
	t.Setenv("MYSQLHOST", "")

	got := buildDSN()
	want := "root:secret123@tcp(mysql.railway.internal:3306)/railway?charset=utf8mb4&parseTime=True&loc=Local"
	if got != want {
		t.Errorf("Expected %q, got %q", want, got)
	}
}

func TestBuildDSN_FromMySQLHostVars(t *testing.T) {
	t.Setenv("MYSQL_URL", "")
	t.Setenv("MYSQLHOST", "mysql.railway.internal")
	t.Setenv("MYSQLPORT", "3306")
	t.Setenv("MYSQLUSER", "admin")
	t.Setenv("MYSQLPASSWORD", "pass456")
	t.Setenv("MYSQLDATABASE", "earsip_db")

	got := buildDSN()
	want := "admin:pass456@tcp(mysql.railway.internal:3306)/earsip_db?charset=utf8mb4&parseTime=True&loc=Local"
	if got != want {
		t.Errorf("Expected %q, got %q", want, got)
	}
}
