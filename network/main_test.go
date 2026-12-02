package main
import("math";"net";"testing")
func TestDistance(t *testing.T){
 if distance(0,0,0,0)!=0{t.Fatal("zero distance")}
 if math.Abs(distance(0,0,0,90)-10007.54)>1{t.Fatal("quarter circumference")}
}
func TestPercentile(t *testing.T){if percentile([]float64{1,2,3,4},.5)!=2.5{t.Fatal("median")}}
func TestPublicIPv4(t *testing.T){
 for _,s:=range []string{"127.0.0.1","10.0.0.1","169.254.169.254","100.64.0.1","192.0.2.1","::1"}{if allowedIPv4(net.ParseIP(s)){t.Fatal(s)}}
 if !allowedIPv4(net.ParseIP("8.8.8.8")){t.Fatal("public")}
}
func TestSelect(t *testing.T){
 makeAnchor:=func(id,asn int,lat,lon float64)Anchor{a:=Anchor{ID:id,ASN:asn,IP:"8.8.8.8",Country:"US"};a.Geometry.Coordinates=[]float64{lon,lat};return a}
 all:=[]Anchor{makeAnchor(1,1,0,0),makeAnchor(2,2,0,1),makeAnchor(3,2,0,2),makeAnchor(4,3,0,10),makeAnchor(5,4,0,25),makeAnchor(6,5,0,90)}
 result:=selectAnchors(all,Geo{Valid:true,ASN:1},2);seen:=map[int]bool{}
 if len(result)!=4{t.Fatalf("got %d",len(result))}
 for _,a:=range result{if a.ASN==1||seen[a.ASN]||a.Distance==nil{t.Fatal(a)};seen[a.ASN]=true}
}
func TestEndpoint(t *testing.T){
 s,e:=endpoint("//example.com/test","garbage.php")
 if e!=nil||s!="https://example.com/test/garbage.php"{t.Fatal(s,e)}
 if _,e=endpoint("https://example.com/","https://other.example/");e==nil{t.Fatal("cross origin")}
}
func TestChecksum(t *testing.T){if checksum([]byte{0x08,0,0,0,0,0,0,0})!=0xf7ff{t.Fatal("ICMP checksum")}}
