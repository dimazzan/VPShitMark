// VPShitMark network benchmark. Linux IPv4, standard library only.
package main

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/binary"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "math"
 "net"
 "net/http"
 "net/url"
 "os"
 "sort"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"
)

const version = "0.1.0"
const atlasURL = "https://atlas.ripe.net/api/v2/anchors/?is_active=true&is_disabled=false&page_size=100"
const libreURL = "https://librespeed.org/backend-servers/servers.php"
const mib = 1024 * 1024

type Geo struct {
 IP string `json:"ip,omitempty"`
 City string `json:"city,omitempty"`
 Country string `json:"country,omitempty"`
 Org string `json:"org,omitempty"`
 Loc string `json:"loc,omitempty"`
 ASN int `json:"asn,omitempty"`
 Lat float64 `json:"latitude"`
 Lon float64 `json:"longitude"`
 Valid bool `json:"coordinates_valid"`
}
type Anchor struct {
 ID int `json:"id"`
 IP string `json:"ip_v4"`
 ASN int `json:"as_v4"`
 City string `json:"city"`
 Country string `json:"country"`
 Company string `json:"company"`
 Geometry struct { Coordinates []float64 `json:"coordinates"` } `json:"geometry"`
 Distance *float64 `json:"distance_km,omitempty"`
 Group string `json:"group"`
}
type PingResult struct {
 Anchor Anchor `json:"anchor"`
 Sent int `json:"sent"`
 Received int `json:"received"`
 Samples []float64 `json:"samples_ms"`
 Loss *float64 `json:"loss_pct,omitempty"`
 Min *float64 `json:"min_ms,omitempty"`
 Median *float64 `json:"p50_ms,omitempty"`
 P95 *float64 `json:"p95_ms,omitempty"`
 Jitter *float64 `json:"jitter_mean_abs_ms,omitempty"`
 Error string `json:"error,omitempty"`
}
type SpeedServer struct {
 Name string `json:"name"`
 Server string `json:"server"`
 DL string `json:"dlURL"`
 UL string `json:"ulURL"`
 Ping string `json:"pingURL"`
}
type Candidate struct {
 Name string `json:"name"`
 Host string `json:"host"`
 Provider string `json:"provider"`
 RTT float64 `json:"http_rtt_ms"`
 Download string `json:"download_url"`
 Upload string `json:"upload_url"`
}
type Transfer struct {
 Bytes int64 `json:"confirmed_payload_bytes"`
 Seconds float64 `json:"seconds"`
 Mbps *float64 `json:"mbps,omitempty"`
 Status string `json:"status"`
 Error string `json:"error,omitempty"`
}
type SpeedResult struct {
 Server Candidate `json:"server"`
 Download Transfer `json:"download"`
 Upload Transfer `json:"upload"`
}
type Report struct {
 Version string `json:"version"`
 Started time.Time `json:"started_utc"`
 Location Geo `json:"location"`
 AnchorCatalogCount int `json:"anchor_catalog_count"`
 SpeedCatalogCount int `json:"speed_catalog_count"`
 SpeedReachable int `json:"speed_reachable"`
 PayloadMiBPerDirection int `json:"payload_mib_per_direction"`
 Ping []PingResult `json:"ping"`
 Speed []SpeedResult `json:"speed"`
 Warnings []string `json:"warnings"`
}

// Also reject non-public special-purpose networks while allowing ordinary 192/8 addresses.
func allowedIPv4(ip net.IP) bool {
 v:=ip.To4()
 if v==nil || !v.IsGlobalUnicast() || v.IsPrivate() || v.IsLoopback() || v.IsLinkLocalUnicast() {return false}
 if v[0]==0 || v[0]>=224 || (v[0]==100 && v[1]>=64 && v[1]<=127) || (v[0]==198 && (v[1]==18||v[1]==19)) {return false}
 if v[0]==192 && ((v[1]==0 && (v[2]==0||v[2]==2)) || (v[1]==88&&v[2]==99)) {return false}
 if (v[0]==198&&v[1]==51&&v[2]==100)||(v[0]==203&&v[1]==0&&v[2]==113) {return false}
 return true
}

func directDial(ctx context.Context, network, addr string) (net.Conn,error) {
 host,port,err:=net.SplitHostPort(addr)
 if err!=nil {return nil,err}
 ips,err:=net.DefaultResolver.LookupIP(ctx,"ip4",host)
 if err!=nil {return nil,err}
 d:=net.Dialer{Timeout:4*time.Second,KeepAlive:15*time.Second}
 last:=errors.New("no public IPv4 address")
 for _,ip:=range ips {
  if !allowedIPv4(ip) {continue}
  c,e:=d.DialContext(ctx,"tcp4",net.JoinHostPort(ip.String(),port))
  if e==nil {return c,nil}
  last=e
 }
 return nil,last
}
func client() *http.Client {
 return &http.Client{Transport:&http.Transport{
  DialContext:directDial, TLSHandshakeTimeout:5*time.Second,
  ResponseHeaderTimeout:8*time.Second, IdleConnTimeout:20*time.Second,
  MaxIdleConns:64, MaxIdleConnsPerHost:8, DisableCompression:true,
 },CheckRedirect:func(req *http.Request, via []*http.Request) error {
  return http.ErrUseLastResponse
 }}
}
func request(ctx context.Context,c *http.Client,method,rawURL string,body io.Reader)(*http.Response,error){
 u,e:=url.Parse(rawURL)
 if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil{return nil,errors.New("invalid HTTPS endpoint")}
 req,e:=http.NewRequestWithContext(ctx,method,u.String(),body)
 if e!=nil{return nil,e}
 req.Header.Set("User-Agent","VPShitMark/"+version)
 req.Header.Set("Cache-Control","no-cache")
 req.Header.Set("Accept-Encoding","identity")
 if method=="POST"{req.Header.Set("Content-Type","application/octet-stream")}
 res,e:=c.Do(req)
 if e!=nil{return nil,e}
 if res.StatusCode<200||res.StatusCode>=300{res.Body.Close();return nil,fmt.Errorf("HTTP %d",res.StatusCode)}
 return res,nil
}
func getJSON(c *http.Client,rawURL string,out any)error{
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 res,e:=request(ctx,c,"GET",rawURL,nil);if e!=nil{return e};defer res.Body.Close()
 return json.NewDecoder(io.LimitReader(res.Body,16*mib)).Decode(out)
}
func locate(c *http.Client)(Geo,error){
 var g Geo
 if e:=getJSON(c,"https://ipinfo.io/json",&g);e!=nil{return g,e}
 parts:=strings.Split(g.Loc,",")
 if len(parts)==2{
  lat,e1:=strconv.ParseFloat(parts[0],64);lon,e2:=strconv.ParseFloat(parts[1],64)
  if e1==nil&&e2==nil&&math.Abs(lat)<=90&&math.Abs(lon)<=180{g.Lat=lat;g.Lon=lon;g.Valid=true}
 }
 if fields:=strings.Fields(g.Org);len(fields)>0{g.ASN,_=strconv.Atoi(strings.TrimPrefix(fields[0],"AS"))}
 if !g.Valid{return g,errors.New("GeoIP coordinates unavailable")}
 return g,nil
}
func distance(lat1,lon1,lat2,lon2 float64)float64{
 r:=math.Pi/180
 a:=math.Pow(math.Sin((lat2-lat1)*r/2),2)+math.Cos(lat1*r)*math.Cos(lat2*r)*math.Pow(math.Sin((lon2-lon1)*r/2),2)
 return 6371*2*math.Asin(math.Sqrt(math.Min(1,math.Max(0,a))))
}
func anchors(c *http.Client)([]Anchor,error){
 next:=atlasURL
 all:=[]Anchor{}
 seen:=map[string]bool{}
 for page:=0;next!=""&&page<40;page++{
  u,e:=url.Parse(next)
  if e!=nil||u.Scheme!="https"||u.Hostname()!="atlas.ripe.net"||seen[next]{return all,errors.New("invalid Atlas pagination")}
  seen[next]=true
  var p struct{Next string `json:"next"`;Results []Anchor `json:"results"`}
  if e:=getJSON(c,next,&p);e!=nil{return all,e}
  all=append(all,p.Results...)
  next=p.Next
 }
 if next!=""{return all,errors.New("Atlas pagination limit reached")}
 return all,nil
}
func selectAnchors(all []Anchor,g Geo,n int)[]Anchor{
 valid:=[]Anchor{}
 for _,a:=range all{
  if !allowedIPv4(net.ParseIP(a.IP))||a.IP==g.IP||a.ASN<=0||a.ASN==g.ASN||len(a.Geometry.Coordinates)<2{continue}
  lon,lat:=a.Geometry.Coordinates[0],a.Geometry.Coordinates[1]
  if math.Abs(lat)>90||math.Abs(lon)>180{continue}
  if g.Valid{
   d:=distance(g.Lat,g.Lon,lat,lon);a.Distance=&d
   switch{case d<500:a.Group="local";case d<2000:a.Group="regional";case d<5000:a.Group="continental";default:a.Group="long-haul"}
  }else{a.Group="global-unlocated"}
  valid=append(valid,a)
 }
 sort.Slice(valid,func(i,j int)bool{
  if g.Valid && *valid[i].Distance!=*valid[j].Distance{return *valid[i].Distance<*valid[j].Distance}
  return valid[i].ID<valid[j].ID
 })
 out:=[]Anchor{};used:=map[int]bool{}
 if !g.Valid{
  // Farthest-point sampling provides broad geographic spread without knowing the source.
  for len(out)<4*n{
   best:=-1;score:=-1.0
   for i,a:=range valid{
    if used[a.ASN]{continue}
    d:=20050.0
    for _,b:=range out{d=math.Min(d,distance(a.Geometry.Coordinates[1],a.Geometry.Coordinates[0],b.Geometry.Coordinates[1],b.Geometry.Coordinates[0]))}
    if d>score{score=d;best=i}
   }
   if best<0{break};a:=valid[best];out=append(out,a);used[a.ASN]=true
  }
  return out
 }
 for _,group:=range []string{"local","regional","continental","long-haul"}{
  pool:=[]Anchor{}
  for _,a:=range valid{if a.Group==group{pool=append(pool,a)}}
  // Sample the whole distance band rather than always selecting its nearest edge.
  countries:=map[string]bool{}
  for slot:=0;slot<n;slot++{
   if len(pool)==0{break}
   target:=0
   if group!="local"&&n>1{target=slot*(len(pool)-1)/(n-1)}
   best:=-1;bestScore:=math.Inf(1)
   for i,a:=range pool{
    if used[a.ASN]{continue}
    s:=math.Abs(float64(i-target))
    if group!="local"&&countries[a.Country]{s+=float64(len(pool))}
    if s<bestScore{best=i;bestScore=s}
   }
   if best<0{break}
   a:=pool[best];used[a.ASN]=true;countries[a.Country]=true;out=append(out,a)
  }
 }
 return out
}
func checksum(b []byte)uint16{
 var s uint32
 for i:=0;i+1<len(b);i+=2{s+=uint32(binary.BigEndian.Uint16(b[i:i+2]))}
 if len(b)%2!=0{s+=uint32(b[len(b)-1])<<8}
 for s>>16!=0{s=(s&0xffff)+(s>>16)}
 return ^uint16(s)
}
func pingSocket()(int,bool,error){
 fd,e:=syscall.Socket(syscall.AF_INET,syscall.SOCK_DGRAM|syscall.SOCK_CLOEXEC,syscall.IPPROTO_ICMP)
 if e==nil{return fd,false,nil}
 fd,e=syscall.Socket(syscall.AF_INET,syscall.SOCK_RAW|syscall.SOCK_CLOEXEC,syscall.IPPROTO_ICMP)
 return fd,true,e
}
func percentile(sorted []float64,p float64)float64{
 if len(sorted)==0{return 0}
 x:=p*float64(len(sorted)-1);i:=int(x);f:=x-float64(i)
 if i+1==len(sorted){return sorted[i]}
 return sorted[i]+(sorted[i+1]-sorted[i])*f
}
func ptr(v float64)*float64{return &v}
func measurePing(a Anchor,count int)PingResult{
 r:=PingResult{Anchor:a,Samples:[]float64{}}
 fd,raw,e:=pingSocket()
 if e!=nil{r.Error="ICMP socket unavailable (ping_group_range or CAP_NET_RAW): "+e.Error();return r}
 defer syscall.Close(fd)
 ip:=net.ParseIP(a.IP).To4()
 if ip==nil{r.Error="invalid IPv4";return r}
 sa:=&syscall.SockaddrInet4{};copy(sa.Addr[:],ip)
 if e:=syscall.Connect(fd,sa);e!=nil{r.Error=e.Error();return r}
 b:=make([]byte,32);b[0]=8;binary.BigEndian.PutUint16(b[4:6],uint16(os.Getpid()))
 if _,e:=rand.Read(b[8:]);e!=nil{r.Error=e.Error();return r}
 buf:=make([]byte,2048)
 var jitterSum float64;var pairs int;var previous float64;lastSeq:=-2
 for seq:=0;seq<count;seq++{
  if seq>0{time.Sleep(120*time.Millisecond)}
  binary.BigEndian.PutUint16(b[6:8],uint16(seq));b[2]=0;b[3]=0
  binary.BigEndian.PutUint16(b[2:4],checksum(b))
  start:=time.Now();deadline:=start.Add(1500*time.Millisecond)
  if _,e:=syscall.Write(fd,b);e!=nil{r.Error="send: "+e.Error();break};r.Sent++
  for time.Now().Before(deadline){
   tv:=syscall.NsecToTimeval(time.Until(deadline).Nanoseconds())
   if e:=syscall.SetsockoptTimeval(fd,syscall.SOL_SOCKET,syscall.SO_RCVTIMEO,&tv);e!=nil{r.Error=e.Error();break}
   n,from,e:=syscall.Recvfrom(fd,buf,0)
   if e==syscall.EINTR{continue};if e!=nil{if e!=syscall.EAGAIN&&e!=syscall.EWOULDBLOCK{r.Error="receive: "+e.Error()};break}
   if src,ok:=from.(*syscall.SockaddrInet4);ok&&src.Addr!=sa.Addr{continue}
   packet:=buf[:n]
   if raw && len(packet)>0 && packet[0]>>4==4{
    h:=int(packet[0]&15)*4;if h<20||h>len(packet){continue};packet=packet[h:]
   }
   if len(packet)<len(b)||packet[0]!=0||packet[1]!=0||binary.BigEndian.Uint16(packet[6:8])!=uint16(seq)||!bytes.Equal(packet[8:len(b)],b[8:]){continue}
   ms:=float64(time.Since(start))/float64(time.Millisecond)
   r.Samples=append(r.Samples,ms);r.Received++
   if lastSeq==seq-1{jitterSum+=math.Abs(ms-previous);pairs++}
   previous=ms;lastSeq=seq;break
  }
 }
 if r.Sent>0{r.Loss=ptr(100*float64(r.Sent-r.Received)/float64(r.Sent))}
 if len(r.Samples)>0{
  s:=append([]float64(nil),r.Samples...);sort.Float64s(s)
  r.Min=ptr(s[0]);r.Median=ptr(percentile(s,.5));r.P95=ptr(percentile(s,.95))
 }
 if pairs>0{r.Jitter=ptr(jitterSum/float64(pairs))}
 return r
}
func endpoint(base,path string)(string,error){
 if strings.HasPrefix(base,"//"){base="https:"+base}
 u,e:=url.Parse(base)
 if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||path==""{return "",errors.New("invalid HTTPS server")}
 if !strings.HasSuffix(u.Path,"/"){u.Path+="/"}
 ref,e:=url.Parse(path);if e!=nil{return "",e}
 v:=u.ResolveReference(ref)
 if v.Scheme!="https"||v.Host!=u.Host||v.User!=nil{return "",errors.New("cross-origin endpoint")}
 return v.String(),nil
}
func addQuery(s string,values map[string]string)string{
 u,e:=url.Parse(s);if e!=nil{return s};q:=u.Query();for k,v:=range values{q.Set(k,v)};u.RawQuery=q.Encode();return u.String()
}
func provider(name,host string)string{
 if i:=strings.LastIndex(name,"(");i>=0&&strings.HasSuffix(name,")"){return strings.ToLower(strings.TrimSpace(name[i+1:len(name)-1]))}
 return host
}
func probeSpeed(c *http.Client,s SpeedServer)(Candidate,error){
 dl,e:=endpoint(s.Server,s.DL);if e!=nil{return Candidate{},e}
 ul,e:=endpoint(s.Server,s.UL);if e!=nil{return Candidate{},e}
 ping,e:=endpoint(s.Server,s.Ping);if e!=nil{return Candidate{},e}
 u,_:=url.Parse(dl)
 cand:=Candidate{Name:s.Name,Host:u.Hostname(),Provider:provider(s.Name,u.Hostname()),Download:dl,Upload:ul}
 // First request warms DNS/TLS; second measures HTTP request/response time, not ICMP.
 for i:=0;i<2;i++{
  ctx,cancel:=context.WithTimeout(context.Background(),4*time.Second)
  start:=time.Now();res,e:=request(ctx,c,"GET",addQuery(ping,map[string]string{"r":strconv.FormatInt(time.Now().UnixNano(),10)}),nil)
  if e==nil{_,e=io.Copy(io.Discard,io.LimitReader(res.Body,16384));res.Body.Close()}
  cand.RTT=float64(time.Since(start))/float64(time.Millisecond);cancel()
  if e!=nil{return Candidate{},e}
 }
 return cand,nil
}
func speedCandidates(c *http.Client)([]Candidate,int,error){
 var servers []SpeedServer
 if e:=getJSON(c,libreURL,&servers);e!=nil{return nil,0,e}
 out:=[]Candidate{};var mu sync.Mutex;var wg sync.WaitGroup;sem:=make(chan struct{},12)
 // Bound the work even if a catalog unexpectedly grows.
 if len(servers)>180{servers=servers[:180]}
 for _,s:=range servers{
  sem<-struct{}{};wg.Add(1)
  go func(s SpeedServer){defer wg.Done();defer func(){<-sem}()
   if x,e:=probeSpeed(c,s);e==nil{mu.Lock();out=append(out,x);mu.Unlock()}
  }(s)
 }
 wg.Wait()
 sort.Slice(out,func(i,j int)bool{if out[i].RTT==out[j].RTT{return out[i].Host<out[j].Host};return out[i].RTT<out[j].RTT})
 return out,len(servers),nil
}
func chooseSpeed(all []Candidate,n int)[]Candidate{
 out:=[]Candidate{};hosts:=map[string]bool{};providers:=map[string]bool{}
 for i:=0;i<n&&len(all)>0;i++{
  target:=0;if n>1{target=i*(len(all)-1)/(n-1)}
  best:=-1;score:=math.Inf(1)
  for j,a:=range all{
   if hosts[a.Host]{continue}
   s:=math.Abs(float64(j-target));if providers[a.Provider]{s+=float64(len(all))}
   if s<score{best=j;score=s}
  }
  if best<0{break};a:=all[best];out=append(out,a);hosts[a.Host]=true;providers[a.Provider]=true
 }
 return out
}
func transfer(c *http.Client,ep string,upload bool,totalMiB int,payload []byte)Transfer{
 const streams=4
 limit:=int64(totalMiB*mib/streams)
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 start:=time.Now();var wg sync.WaitGroup;var mu sync.Mutex;var confirmed int64;var errs []string
 for i:=0;i<streams;i++{
  wg.Add(1);go func(){defer wg.Done()
   var count int64;var err error
   for count<limit&&ctx.Err()==nil{
    chunk:=limit-count
    if upload{
     if chunk>int64(len(payload)){chunk=int64(len(payload))}
     res,e:=request(ctx,c,"POST",addQuery(ep,map[string]string{"r":strconv.FormatInt(time.Now().UnixNano(),10)}),bytes.NewReader(payload[:int(chunk)]))
     if e!=nil{err=e;break}
     _,e=io.Copy(io.Discard,io.LimitReader(res.Body,16384));res.Body.Close()
     if e!=nil{err=e;break};count+=chunk
    }else{
     if chunk>32*mib{chunk=32*mib}
     res,e:=request(ctx,c,"GET",addQuery(ep,map[string]string{"ckSize":strconv.FormatInt((chunk+mib-1)/mib,10),"r":strconv.FormatInt(time.Now().UnixNano(),10)}),nil)
     if e!=nil{err=e;break}
     ct:=strings.ToLower(res.Header.Get("Content-Type"))
     if !strings.Contains(ct,"octet-stream")&&!strings.Contains(ct,"force-download")&&!strings.Contains(ct,"application/binary"){
      res.Body.Close();err=fmt.Errorf("unexpected download content-type %q",ct);break
     }
     got,e:=io.CopyN(io.Discard,res.Body,chunk);res.Body.Close();count+=got
     if e!=nil{err=e;break}
    }
   }
   if count<limit&&err==nil{err=ctx.Err()}
   mu.Lock();confirmed+=count;if err!=nil{errs=append(errs,err.Error())};mu.Unlock()
  }()
 }
 wg.Wait()
 elapsed:=time.Since(start).Seconds()
 r:=Transfer{Bytes:confirmed,Seconds:elapsed,Status:"ok"}
 if confirmed>0&&elapsed>0{r.Mbps=ptr(float64(confirmed)*8/elapsed/1e6)}
 if confirmed<int64(totalMiB*mib){r.Status="partial"}
 if confirmed==0{r.Status="failed"}
 if len(errs)>0{r.Error=errs[0]}
 return r
}
func val(p *float64)string{if p==nil{return "-"};return fmt.Sprintf("%.2f",*p)}
func printReport(r Report){
 fmt.Printf("VPShitMark Network %s | IPv4 | %s %s | %s\n",r.Version,r.Location.City,r.Location.Country,r.Location.Org)
 fmt.Printf("\nICMP: %d selected / %d catalog anchors (unique ASN)\n",len(r.Ping),r.AnchorCatalogCount)
 fmt.Printf("%-18s %-22s %8s %8s %8s %8s %8s %s\n","GROUP","CITY / ASN","KM","P50 ms","P95 ms","JIT ms","LOSS %","IP")
 for _,p:=range r.Ping{
  a:=p.Anchor
  fmt.Printf("%-18s %-22s %8s %8s %8s %8s %8s %s (%d/%d)\n",a.Group,fmt.Sprintf("%s/%s AS%d",a.City,a.Country,a.ASN),val(a.Distance),val(p.Median),val(p.P95),val(p.Jitter),val(p.Loss),a.IP,p.Received,p.Sent)
  if p.Error!=""{fmt.Println("  !",p.Error)}
 }
 for _,g:=range []string{"local","regional","continental","long-haul","global-unlocated"}{
  var ms []float64;sent,recv,selected:=0,0,0
  for _,p:=range r.Ping{if p.Anchor.Group==g{selected++;sent+=p.Sent;recv+=p.Received;if p.Median!=nil{ms=append(ms,*p.Median)}}}
  if selected==0{continue};sort.Float64s(ms)
  median:="-";if len(ms)>0{median=fmt.Sprintf("%.2f",percentile(ms,.5))}
  loss:="-";if sent>0{loss=fmt.Sprintf("%.2f%%",100*float64(sent-recv)/float64(sent))}
  fmt.Printf("  %-18s median=%s ms | loss=%s | responding=%d/%d\n",g,median,loss,len(ms),selected)
 }
 fmt.Printf("\nHTTP speed: %d/%d catalog endpoints reachable, %d MiB/direction/selected server\n",r.SpeedReachable,r.SpeedCatalogCount,r.PayloadMiBPerDirection)
 for _,s:=range r.Speed{
  fmt.Printf("%s [%s] HTTP RTT %.2f ms\n",s.Server.Name,s.Server.Host,s.Server.RTT)
  fmt.Printf("  DL %s Mbps (%s; %.1f MiB) | UL %s Mbps (%s; %.1f MiB)\n",val(s.Download.Mbps),s.Download.Status,float64(s.Download.Bytes)/mib,val(s.Upload.Mbps),s.Upload.Status,float64(s.Upload.Bytes)/mib)
  if s.Download.Error!=""{fmt.Println("  DL:",s.Download.Error)};if s.Upload.Error!=""{fmt.Println("  UL:",s.Upload.Error)}
 }
 for _,w:=range r.Warnings{fmt.Println("Warning:",w)}
 fmt.Println("\nHTTP payload goodput, not guaranteed port capacity. No normalized score yet.")
}
func main(){
 jsonOut:=flag.Bool("json",false,"JSON report on stdout")
 perBand:=flag.Int("per-band",4,"ICMP targets per distance band (1-8)")
 count:=flag.Int("count",10,"ICMP requests per target (3-30)")
 speedN:=flag.Int("speed-nodes",3,"HTTP speed endpoints (0-5)")
 size:=flag.Int("mib",64,"payload MiB per direction per speed endpoint (16-512, multiple of 4)")
 skipPing:=flag.Bool("skip-ping",false,"skip ICMP and Atlas catalog")
 versionOnly:=flag.Bool("version",false,"print version")
 flag.Parse()
 if *versionOnly{fmt.Println(version);return}
 if *perBand<1||*perBand>8||*count<3||*count>30||*speedN<0||*speedN>5||*size<16||*size>512||*size%4!=0{fmt.Fprintln(os.Stderr,"invalid benchmark limits");os.Exit(2)}
 if *skipPing&&*speedN==0{fmt.Fprintln(os.Stderr,"both tests disabled");os.Exit(2)}
 r:=Report{Version:version,Started:time.Now().UTC(),PayloadMiBPerDirection:*size,Ping:[]PingResult{},Speed:[]SpeedResult{},Warnings:[]string{}}
 c:=client();defer c.CloseIdleConnections()
 fmt.Fprintln(os.Stderr,"Discovering public IP and approximate location...")
 g,e:=locate(c);r.Location=g
 if e!=nil{r.Warnings=append(r.Warnings,"GeoIP: "+e.Error()+"; geographic normalization unavailable")}
 if !*skipPing{
  fmt.Fprintln(os.Stderr,"Discovering RIPE Atlas anchors...")
  all,e:=anchors(c);r.AnchorCatalogCount=len(all)
  if e!=nil{r.Warnings=append(r.Warnings,"Atlas: "+e.Error())}
  selected:=selectAnchors(all,g,*perBand);r.Ping=make([]PingResult,len(selected))
  if len(selected)==0{r.Warnings=append(r.Warnings,"No eligible Atlas anchors")}
  fmt.Fprintf(os.Stderr,"Measuring ICMP to %d distinct ASNs...\n",len(selected))
  var wg sync.WaitGroup;sem:=make(chan struct{},16)
  for i,a:=range selected{sem<-struct{}{};wg.Add(1);go func(i int,a Anchor){defer wg.Done();defer func(){<-sem}();r.Ping[i]=measurePing(a,*count)}(i,a)}
  wg.Wait()
 }
 if *speedN>0{
  fmt.Fprintln(os.Stderr,"Discovering and probing LibreSpeed endpoints...")
  all,n,e:=speedCandidates(c);r.SpeedCatalogCount=n;r.SpeedReachable=len(all)
  if e!=nil{r.Warnings=append(r.Warnings,"LibreSpeed: "+e.Error())}
  selected:=chooseSpeed(all,*speedN)
  if len(selected)<*speedN{r.Warnings=append(r.Warnings,"Fewer usable speed endpoints than requested")}
  payload:=make([]byte,4*mib)
  if _,e:=rand.Read(payload);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
  for _,s:=range selected{
   fmt.Fprintf(os.Stderr,"Testing %s (%.2f ms HTTP RTT), up to %d MiB each direction...\n",s.Name,s.RTT,*size)
   dl:=transfer(c,s.Download,false,*size,payload)
   ul:=transfer(c,s.Upload,true,*size,payload)
   r.Speed=append(r.Speed,SpeedResult{Server:s,Download:dl,Upload:ul})
  }
 }
 if *jsonOut{enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");if e:=enc.Encode(r);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}else{printReport(r)}
 for _,p:=range r.Ping{if p.Received>0{return}}
 for _,s:=range r.Speed{if s.Download.Mbps!=nil||s.Upload.Mbps!=nil{return}}
 os.Exit(1)
}
