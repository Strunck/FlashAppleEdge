# FlashApple

# Produkt Ziel
Minimierung der Risiken durch DCA-Lagerung. 

## Risiken 
- Gärung durch Unterschreitung der Sauerstoffgrenzen
- Verlust der Qualität

## Lösung
- Proaktive Fluoreszenz-Messung auf der Apfeloberfläche
- KI-gestützes Assistenzsystem
- Alamierung bei Gefahr von Qualitätsverlusten

# Produkt Backlog
|Id|Artifakt|Erledigt|
| ---| --- | --- |
|1| Montagearbeiten                                                 |09-2026|
|1.1| Installation der Walz-Sensoren                                |09-2026|
|1.2| Testen das Daten kommen                                       |09-2026|
|1.3| LAN bei PS5 prüfen                                            |---|
||    ||
|2| Assistensystem Software                                         |---|
|2.1| Konfiguration auf Basis von ini Datei                         |09-2026|
|2.2| Auslesen der Sensoren mit Modbus                              |09-2026|
||    ||
|2.3| Edge (Vor Ort Server)                                         |---|
|2.3.1| Speichern in einer CSV-Datei                                |09-2026|
|2.3.2| Speichern in Zeitreihendatenbank                            |---|
|2.3.3| Software als Service installieren                           |---|
|2.3.4| Externen Zugang Einrichten                                  |---|
||    ||
|2.4| Speichern in Zentraler Datenbank                              |---|
|2.4.1| Aufbereitung der Sensordaten für Pull-Basiertes Speichern   |09-2026|
|2.4.2| Y-Messung zeigt immer 0 über prometheus /metric             |---|
||    ||
|2.5| Cloud Server                                                  |---|
|2.5.1| Zeitreihendatenbank in Betrieb nehem                        |---|
|2.5.2| HTML Dashboards                                             |---|
|2.5.3| Grafana Dashboards                                          |---|
|2.5.4| Nats Service einrichten                                     |---|
||    ||    
|3| Benutzerinterface Lokal                                         |---|
|3.1| Konfiguration aus Ini Datei anzeigen                          |09-2026|
|3.2| CSV Daten anzeigen                                            |12-2026|
|3.2.1| Navigation der Tabelle.                                     |---|
|3.2.2| Prüfe ob Reihenfolge F1,F2,Y1,Y2 in Tabelle korrekt         |---|
|3.3| Inbetriebnahme durchführen                                    |---|
|3.3.1| Autogain, F-/Y-Messung, Werkseinstellung auslösen           |16-12-2026|
|3.3.2| Fehlermeldungen                                             |---|
|3.3.3| Anleitung bei Fehlern                                       |---|
|3.3.4| Check, das sich Einstellungen nach Trigger ändern           |---|
|3.4| Einstellungen der Einzel-Sensoren anzeigen                    |---|
||    ||    
|4| Alarme                                                          |---|
|4.1| Störung der Internetverbindung Cloud-Edge                     |---|
|4.2| Störung Cloud Server                                          |---|
|4.3| Störung Edge Server                                           |---|
|4.4| Störung Modbus Kommunikation zu den Sensoren                  |---|
|4.3| Alarmgruppen                                                  |---|
|4.3.1| Admins                                                      |---|
|4.3.2| Berater                                                     |---|
|4.3.3| Betreiber                                                   |---|
||    ||    
|5| KI-Auswertung                                                   |---|
|5.1| F1,F2,Y1,Y2                                                   |---|
|5.2| Manuelles Festlegen der Grenzwerte F1,F2,Y1,Y2                |---|
|5.3| Zusätzliche O2/CO2-Werte                                      |---|
|5.4| Zusätzliche Temperatur-Werte                                  |---|
|5.5| Sonstige Werte                                                |---|

# Sprints
## 1.Sprint 16.12.2026 18:00 Uhr
### Backlog für diesen Sprint
- 3.2: CSV Daten anzeigen
    - Die letzten CSV Daten werden auf einer Seite angezeigt. 
    - **Fertig, wenn** die CSV auf dem lokalen Dashboard angezeigt werden.
- 3.3.1: Autogain, F-/Y-Messung, Werkseinstellung auslösen
    - Über Buttons werden die Aktionen getriggert. 
    - **Fertig, wenn** bei den vor Ort Tests keine Fehlermeldungen kommen.

## 2.Sprint 18.12.2026 18:00 Uhr
### Retrospektive
Noch nicht klar, ob die Trigger Aktionen ausgelöst werden. Dazu müssten sich theoretisch die Einstellungen verändern. -> Artifakt 3.4 ergänzt

### Backlog für diesen Sprint
- Software als Service installieren
    - **Fertig, wenn** nach Neustart PC noch UI aufgerufen werden kann
- 2.4.2: Y-Messung zeigt immer 0 über prometheus /metric
    - **Fertig, wenn** Y-Messung über Metrics Endpoint als float angezeigt werden
- 2.5.1: Zeitreihendatenbank in Betrieb nehem Server
    - auf ion-peng victoriametrics und vmagent installieren
    - **Fertig, wenn** victoriametrics läuft und vmagent konfiguriert ist
- 2.3.4: Externen Zugang Einrichten
    - bestehende Infra und Zugänge für Stakeholder einrichten
    - Einverständnisse einholen
    - **Fertig, wenn** stakeholde Zugriff haben
- 3.2.2: Prüfe ob Reihenfolge F1,F2,Y1,Y2 in Tabelle korrekt
    - **Fertig, wenn** Prüfung erfolgt und ggf. korrigiert
    