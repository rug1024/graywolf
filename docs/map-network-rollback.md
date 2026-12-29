# Rückbau der Karten-Kanalzuordnung, 29. Dezember 2026

Der Nutzer möchte ausdrücklich zum Verhalten vor Einführung der
Karten-Kanalzuordnung zurück. Bezug ist der ausgelieferte Stand `6b8fcfca`.
MeshCom wird nicht weiter in Graywolf eingebunden.

## Umfang

- Empfangsnetz-Auswahl, browserlokale Kanalzuordnung, MeshCom-Badges und
  LoRa-iGate-Selektor entfernen. Nicht nur das Menü verstecken.
- Kartenprojektion, Stationscache, History-Schreibpfad und Stations-API auf
  den Stand vor `93bcd63` / `643c60ea` zurücksetzen. Die normale gemeinsame
  Stationsansicht und die alten Layer-/Zeit-/RF-Filter bleiben erhalten.
- Die unabhängige Paketsuchkorrektur aus `981c74fe` erhalten. Der ältere
  Eingangskanal bleibt für Logs, Nachrichten, Antworten und ACKs verfügbar.
- KISS-Transport, LoRa-TNC-Verbindung, RF→IS-Schalter, Pfade, #612, #662,
  #685, #686, #689 und die #713-Anpassung nicht mit zurücknehmen.
- Android ist eingestellt; fruehere Android-Arbeit ist nur Archiv. Keine
  weiteren APKs pflegen, bauen oder signieren. Keine privaten Themes laden.

## Vorhandene Daten

Die zurückgenommenen Builds haben zusätzliche `rx:`-Historyzeilen für
Empfangswege und additive SQLite-Spalten angelegt. Beim Laden nur die
normalen Stations-/Objektzeilen verwenden, damit alte Empfangsweg-Kopien
nicht als zusätzliche Stationen erscheinen. Vorhandene Zeilen und Spalten
nicht löschen. Der History-Test prüft Wiederöffnen, Stationsauswahl und
weitere Schreibvorgänge mit diesem erweiterten Altbestand.

Alte Empfangsnetz-Einstellungen im Browser werden nicht mehr verwendet.
Andere Bedienereinstellungen bleiben bestehen. Die frühere MeshCom-KISS-
Verbindung in der Geräteoberfläche deaktiviert lassen oder entfernen;
der Quellcode-Rückbau verändert nicht ungefragt eine Gerätedatenbank.

## Freigabegrenze

Dies ist ein vorbereiteter Quellcode-Rückbau, keine Diagnose einer belegten
Funkursache. Die beobachtete LoRa-Pause ist dadurch nicht nachträglich erklärt.
Der Serverbuild c8388ee7 wurde nach ausdruecklichem Auftrag erfolgreich
gebaut und ausgeliefert; eine Installation ist noch nicht bestaetigt.
Ein Hardwaretest ist ein separater Schritt. Aktuelle Vorgaben stehen in
[project-state.md](project-state.md).
