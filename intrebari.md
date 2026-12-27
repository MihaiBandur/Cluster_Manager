# Întrebări pentru laborant

## A&A Services

1. **Adminul inițial.** Specificația spune că este „inserat manual în baza de date”. La noi serviciul îl creează la pornire, din variabile de mediu. Este acceptat sau trebuie un script SQL?

2. **Dezactivarea unui cont neactivat.** Un astfel de cont are `password = NULL`, deci s-ar mai putea activa. Punem în câmpul `password` un marcaj (`!`) la dezactivare, ca să fie definitivă. Este o soluție acceptabilă?

3. **Biblioteca client din laboratorul 2.** Mai este necesară biblioteca testată din consolă, sau sunt suficiente interfața React, testele automate și colecția Bruno?

4. **Claim-ul `iss`.** Ce adresă trebuie să conțină: cea din rețeaua Docker (`auth:50051`) sau cea publică, de pe calculatorul gazdă?

5. **Activarea unui cont inexistent.** Întoarcem `NOT_FOUND`. Este corect, sau preferați `PERMISSION_DENIED`, ca să nu se poată afla ce conturi există?

## Baza de date

6. **Denumirile câmpurilor.** Trebuie respectate exact numele din tabele (`username`, `name`, `type`)? Kit-ul de executor folosește `tip` în câmpul `target`.

## Serviciile REST

7. **WebSocket.** Este suficientă deschiderea conexiunii prin HTTP/1.1 (`Upgrade`), sau trebuie și HTTP/2 (`CONNECT`, RFC 8441)?

## Docker

8. **Parole.** Sunt suficiente variabilele de mediu, sau se punctează folosirea `secrets`?

9. **Utilizator `root`.** `job-management` rulează ca `root`, pentru că executorul din kit citește cheia SSH. Este acceptat?

10. **Executorul din kit.** Îl pornim printr-un script propriu, care construiește `MONGODB_URI` din secret, fără să modificăm codul kit-ului. Este permis?

11. **Imagini fără shell și rootless.** `job-status` folosește o imagine distroless, fără shell, iar procesul nu rulează ca `root`.
    - De ce am vrea un container fără shell, care rulează fără `root`?
    - Ce înseamnă, de fapt, „rootless”: că procesul din container nu este `root`, sau că Docker însuși rulează fără `root` pe calculatorul gazdă?
    - Cum se face debugging într-un container care nu are nici shell, nici `root`?

12. **`cap_drop` la imaginile care pornesc ca `root`.** În curs apare: „Unele imagini oficiale (ex.: bazele de date) pornesc ca root și schimbă apoi utilizatorul; pentru acestea, `--cap-drop ALL` trebuie completat cu capabilitățile cerute de scriptul de pornire (sau omis).” La noi, MariaDB pornește ca `root` și trece apoi la utilizatorul `mysql`.
    - Este necesar să punem `cap_drop: ALL` și la astfel de containere, completat cu `cap_add`, sau îl putem omite?
    - Dacă îl punem, cum aflăm corect ce capabilități cere scriptul de pornire?

## Susținere

13. Ce fel de modificare se cere de obicei pe loc, la interviu?
