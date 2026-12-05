package fidelizacion

import("net/http/httptest";"strings";"testing")

func TestConfiguracionDeOrigenesNoPermiteComodines(t *testing.T){
	t.Setenv("ORIGENES_PERMITIDOS","https://cliente.example,http://localhost:5173")
	if v:=origenesFront();len(v)!=2{t.Fatalf("%v",v)}
	t.Setenv("ORIGENES_PERMITIDOS","*")
	if ValidarConfiguracionPublicacion()==nil{t.Fatal("aceptó un comodín")}
}
func TestIPConfiguradaIgnoraXForwardedFor(t *testing.T){
	r:=httptest.NewRequest("POST","/login",nil);r.RemoteAddr="[::1]:1234";r.Header.Set("CF-Connecting-IP","203.0.113.8");r.Header.Set("X-Forwarded-For","1.2.3.4")
	t.Setenv("CABECERA_IP","")
	ip,err:=IPDeUsuario(r);if err!=nil||ip!="::1"{t.Fatalf("local: %s %v",ip,err)}
	t.Setenv("CABECERA_IP","CF-Connecting-IP")
	ip,err=IPDeUsuario(r);if err!=nil||ip!="203.0.113.8"{t.Fatalf("proxy: %s %v",ip,err)}
	r.Header.Set("X-Forwarded-For","9.8.7.6");again,_:=IPDeUsuario(r);if again!=ip{t.Fatal("la cabecera libre cambió la cuenta")}
}
func TestURIProduccionExigeTLSYSanitizaErrores(t *testing.T){
	for _,uri:=range []string{"postgres://usuario:valor-ficticio@db.example/base?sslmode=disable","https://db.example/base","texto no válido"}{
		_,err:=conectarURLHito3(uri);if err==nil||strings.Contains(err.Error(),"valor-ficticio"){t.Fatal("la validación no rechazó o reveló la URI")}
	}
}
