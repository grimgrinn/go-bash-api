Сервис на Go, который умеет удаленно поключаться к Linux-хостам по SSH, размещать на них скрипты по шаблонам, устанавливать агент для отслеживания действий с этими скриптами и принимать события от агента.

установка:
curl -X POST http://localhost:8080/create -H "Content-Type: application/json" -d '{"host":"192.168.122.206","user":"grimgrinn","password":"passwordpassword1","template":"template1"}'