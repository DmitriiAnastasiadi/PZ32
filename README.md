# ПЗ16: Публикация приложения в Kubernetes (минимальный манифест)

Студент: Анастасиади Д.Е. Группа: ПИМО-01-25

## Архитектура

- **Tasks Service**: Go-приложение, слушающее на порту 8082 с поддержкой REST API.
- **Kubernetes Deployment**: Описывает запуск одного или нескольких Pod с контейнером tasks.
- **Kubernetes Service**: Предоставляет стабильную точку доступа к приложению внутри кластера.
- **ConfigMap**: Хранит конфигурацию приложения (порт, уровень логирования, адреса зависимостей).
- **Health Probes**: Readiness и Liveness probes для мониторинга состояния приложения.

## Структура проекта

```
pz16-kubernetes/
├── main.go                      # Go-приложение с REST API и health endpoint
├── go.mod                       # Go модуль
├── Dockerfile                   # Multi-stage образ для контейнеризации
├── deploy.sh                    # Скрипт для развертывания в Kubernetes
├── deploy/
│   └── k8s/
│       ├── configmap.yaml       # ConfigMap с конфигурацией приложения
│       ├── deployment.yaml      # Deployment для запуска контейнера
│       └── service.yaml         # Service для доступа к приложению
└── README.md                    # Документация
```

## Установка зависимостей

### Требования
- Docker (версия 29.0.1 или выше)
- kubectl (подключен к Kubernetes кластеру)
- Kubernetes кластер (minikube, kind, k3s или учебный кластер)

### Подготовка окружения

1. Убедитесь, что Docker запущен:
```powershell
docker --version
```

2. Убедитесь, что kubectl доступен и подключен:
```powershell
kubectl cluster-info
kubectl get nodes
```

## Подготовка docker-образа

### Сборка образа

```powershell
cd pz16-kubernetes
docker build -t techip-tasks:0.1 .
```

**Проверка:**
```powershell
docker images | Select-String 'techip-tasks'
# Результат: techip-tasks:0.1  4b71980e6cfe  25.9MB  8.24MB
```

### Загрузка образа в кластер

Для локальных кластеров необходимо загрузить образ:

```powershell
minikube image load techip-tasks:0.1
```

**Проверка доступности образа:**
```powershell
kubectl describe nodes | Select-String 'Image'
```

## Описание Kubernetes манифестов

### ConfigMap (deploy/k8s/configmap.yaml)

Хранит конфигурацию приложения, которая не должна встраиваться в образ:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: tasks-config
data:
  TASKS_PORT: "8082"
  AUTH_BASE_URL: "http://auth:8081"
  LOG_LEVEL: "info"
```

**Параметры:**
- `TASKS_PORT`: Порт, на котором слушает приложение
- `AUTH_BASE_URL`: URL сервиса авторизации (для демонстрации)
- `LOG_LEVEL`: Уровень логирования приложения

### Deployment (deploy/k8s/deployment.yaml)

Описывает, как запустить контейнер и поддерживать нужное число реплик:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tasks
spec:
  replicas: 1                    # Количество Pod'ов
  selector:
    matchLabels:
      app: tasks                 # Селектор для выбора Pod'ов
  template:
    metadata:
      labels:
        app: tasks
    spec:
      containers:
        - name: tasks
          image: techip-tasks:0.1 # Docker-образ
          imagePullPolicy: IfNotPresent
          ports:
            - containerPort: 8082
          envFrom:
            - configMapRef:
                name: tasks-config  # Подгрузка ConfigMap
          readinessProbe:
            httpGet:
              path: /health       # Endpoint для проверки готовности
              port: 8082
            initialDelaySeconds: 3   # Задержка перед первой проверкой
            periodSeconds: 5         # Интервал проверки
            timeoutSeconds: 2
            failureThreshold: 3
          livenessProbe:
            httpGet:
              path: /health       # Endpoint для проверки жизнеспособности
              port: 8082
            initialDelaySeconds: 10
            periodSeconds: 10
            timeoutSeconds: 2
            failureThreshold: 3
```

**Ключевые элементы:**
- `replicas: 1`: Kubernetes будет поддерживать 1 Pod
- `envFrom`: Подгрузка переменных окружения из ConfigMap
- `readinessProbe`: Проверяет, готово ли приложение принимать запросы
- `livenessProbe`: Проверяет, живо ли приложение

### Service (deploy/k8s/service.yaml)

Предоставляет стабильную точку доступа к приложению:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: tasks
spec:
  type: ClusterIP              # Доступ только внутри кластера
  selector:
    app: tasks                 # Выбирает Pod'ы для маршрутизации
  ports:
    - protocol: TCP
      port: 8082               # Порт Service
      targetPort: 8082         # Порт контейнера
```

**Типы Service:**
- `ClusterIP`: Доступ только внутри кластера (используется в этой работе)
- `NodePort`: Доступ снаружи через IP узла
- `LoadBalancer`: Использует внешний балансировщик нагрузки

## Выполнение практической работы

### Шаг 1: Проверить доступ к кластеру

```powershell
kubectl cluster-info
kubectl get nodes
```
![](misc/prepare%20cuber.png)

### Шаг 2: Собрать docker-образ

```powershell
cd pz16-kubernetes
docker build -t techip-tasks:0.1 .
```
![](misc/docker%20build.png)

### Шаг 3: Загрузить образ в кластер

```powershell
minikube image load techip-tasks:0.1
```
![](misc/kuber%20load.png)

### Шаг 4: Применить ConfigMap

```powershell
kubectl apply -f deploy/k8s/configmap.yaml
```

**Проверка:**
```powershell
kubectl get configmap
kubectl describe configmap tasks-config
```
![](misc/apply%20configmap.png)

### Шаг 5: Применить Deployment

```powershell
kubectl apply -f deploy/k8s/deployment.yaml
```

**Проверка:**
```powershell
kubectl get deployment
kubectl describe deployment tasks
```
![](misc/apply%20deployment.png)

### Шаг 6: Применить Service

```powershell
kubectl apply -f deploy/k8s/service.yaml
```

**Проверка:**
```powershell
kubectl get service
kubectl describe service tasks
```
![](misc/apply%20service.png)

### Шаг 7: Проверить состояние Pod'ов

```powershell
kubectl get pods
```

**Подробное описание Pod'а:**
```powershell
$POD_NAME = kubectl get pods -l app=tasks -o jsonpath='{.items[0].metadata.name}'
kubectl describe pod $POD_NAME
```
![](misc/pods.png)

### Шаг 8: Просмотр логов контейнера

```powershell
$POD_NAME = kubectl get pods -l app=tasks -o jsonpath='{.items[0].metadata.name}'
kubectl logs $POD_NAME
```
![](misc/pod%20logs.png)

### Шаг 9: Проверка readiness и liveness probes

```powershell
kubectl get pods -o wide
kubectl describe pod <pod-name> | Select-String -Pattern 'Probes|Restart'
```
![](misc/pod%20dessribe.png)

### Шаг 10: Доступ к сервису через port-forward

В одном терминале запустите:
```powershell
kubectl port-forward svc/tasks 8082:8082
```


**Проверка здоровья:**
```powershell
curl -i http://localhost:8082/health
```

**Получение всех задач:**
```powershell
curl -i http://localhost:8082/tasks
```

**Получение задачи по ID:**
```powershell
curl -i http://localhost:8082/tasks/1
```

**Создание новой задачи:**
```powershell
Invoke-RestMethod `
  -Method POST `
  -Uri "http://localhost:8082/tasks" `
  -ContentType "application/json" `
  -Body '{"title":"Протестировать приложение","done":false}'
```
![](misc/port%20forward.png)

### Шаг 11: Демонстрация масштабирования

Увеличить число реплик:
```powershell
kubectl scale deployment tasks --replicas=2
```

**Проверка:**
```powershell
kubectl get pods
```
![](misc/replicas.png)

### Шаг 12: Удаление ресурсов

После завершения работы удалить все созданные ресурсы:

```powershell
kubectl delete -f deploy/k8s/service.yaml
kubectl delete -f deploy/k8s/deployment.yaml
kubectl delete -f deploy/k8s/configmap.yaml
```

**Проверка:**
```powershell
kubectl get pods
kubectl get svc
kubectl get configmap
```
![](misc/delete.png)

## Способ обеспечения доступности образа для кластера

В данной работе используется локальный docker-образ, собранный на машине хоста. Для обеспечения доступности образа применены следующие подходы:

1. **Для minikube**: Команда `minikube image load` загружает образ в локальное хранилище minikube.

2. **Для kind**: Команда `kind load docker-image` импортирует образ в registry kind.

3. **Для k3s**: Образ автоматически доступен из Docker Desktop через containerd.

4. **Альтернативный способ - использование registry**:
   - Загрузить образ в Docker Hub или приватный registry
   - Указать полный путь в `image` поля Deployment
   - При необходимости добавить `imagePullSecrets`

В данной работе используется `imagePullPolicy: IfNotPresent`, что предпочитает локальный образ перед загрузкой из registry.

## Дополнительное задание

Реализовано масштабирование Deployment от 1 до 2 реплик:

```powershell
# Увеличение до 2 реплик
kubectl scale deployment tasks --replicas=2

# Проверка
kubectl get pods

# Возврат к 1 реплике
kubectl scale deployment tasks --replicas=1
```
(скрин с командами приведен выше)

При масштабировании Kubernetes автоматически:
- Создает новые Pod'ы
- Балансирует трафик между ними через Service
- Проверяет readiness probes перед добавлением в Service
- При удалении реплик gracefully завершает Pod'ы

## Контрольные вопросы

### 1. Что такое Kubernetes и для чего он используется?

Kubernetes — это система оркестрации контейнеров, предназначенная для автоматического развертывания, масштабирования и управления контейнеризированными приложениями.

### 2. Чем Pod отличается от Deployment?

Pod — это минимальная единица запуска контейнеров в Kubernetes. Deployment управляет Pod’ами: создаёт их, обновляет, перезапускает и поддерживает нужное количество реплик.

### 3. Почему приложение в Kubernetes обычно публикуют через Deployment, а не через одиночный Pod?

Одиночный Pod не обеспечивает отказоустойчивость и автоматически не восстанавливается. Deployment поддерживает стабильное состояние приложения и автоматически пересоздаёт Pod при сбое.

### 4. Зачем нужен Service и почему нельзя строить обращение к приложению напрямую через Pod?

Service обеспечивает стабильный адрес доступа к приложению. Pod’ы могут удаляться и создаваться заново с новыми IP-адресами, поэтому обращаться напрямую к ним ненадёжно.

### 5. Что такое ConfigMap?

ConfigMap — это объект Kubernetes для хранения конфигурационных данных приложения, например переменных окружения и параметров настройки.

### 6. Чем ConfigMap отличается от Secret?

ConfigMap хранит обычные конфигурационные данные, а Secret предназначен для хранения чувствительной информации: паролей, токенов, ключей и сертификатов.

### 7. Для чего используется readiness probe?

Readiness probe проверяет, готово ли приложение принимать запросы. Пока проверка не проходит, Kubernetes не направляет трафик в Pod.

### 8. Для чего используется liveness probe?

Liveness probe проверяет, работает ли приложение корректно. Если проверка не проходит, Kubernetes перезапускает контейнер.

### 9. Почему важно использовать фиксированный тег образа, а не только latest?

Фиксированный тег обеспечивает воспроизводимость и предсказуемость развертывания. Тег `latest` может указывать на разные версии образа в разное время.

### 10. Зачем нужен kubectl port-forward?

Команда `kubectl port-forward` позволяет перенаправить локальный порт на Pod или Service в Kubernetes для локального доступа к приложению.

### 11. Что делает команда kubectl scale deployment ...?

Эта команда изменяет количество реплик Deployment, то есть масштабирует приложение вверх или вниз.

### 12. Почему публикация приложения в Kubernetes считается декларативной?

В Kubernetes описывается желаемое состояние системы в YAML-манифестах, а Kubernetes самостоятельно приводит текущее состояние к указанному.
