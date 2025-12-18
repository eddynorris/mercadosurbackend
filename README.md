# MercadoSur Backend

Backend API para el Sistema Operativo del Comercio Local, construido con Go y siguiendo Clean Architecture.

## Arquitectura

El proyecto sigue los principios de Clean Architecture con las siguientes capas:

- **cmd/**: Puntos de entrada de la aplicación
- **internal/**: Código de la aplicación (no expuesto externamente)
  - **domain/**: Modelos de dominio y interfaces de repositorios
  - **repository/**: Implementación de repositorios para acceso a datos
  - **service/**: Lógica de negocio
  - **handler/**: Controladores HTTP/REST
  - **middleware/**: Middleware de la aplicación
  - **config/**: Configuración y manejo de variables de entorno
  - **server/**: Configuración del servidor HTTP

## Requisitos Previos

- Go 1.21 o superior
- PostgreSQL (via Supabase)
- Cuenta en Supabase

## Configuración

1. Clonar el repositorio
2. Copiar `.env.example` a `.env`
3. Configurar las variables de entorno en `.env`:
   - `SUPABASE_URL`: URL de tu proyecto Supabase
   - `SUPABASE_ANON_KEY`: Clave anónima de Supabase
   - `SUPABASE_SERVICE_KEY`: Clave de servicio de Supabase
   - `JWT_SECRET`: Secreto para firmar JWT tokens

## Instalación

```bash
go mod download
```

## Ejecución

### Desarrollo
```bash
go run cmd/api-server/main.go
```

### Producción
```bash
go build -o mercadosur-api cmd/api-server/main.go
./mercadosur-api
```

## Documentación API

Una vez ejecutando el servidor, puedes acceder a:
- Swagger UI: http://localhost:8080/swagger/
- Health check: http://localhost:8080/health

## Testing

```bash
go test ./...
```

## Características Implementadas

### Fase 0 - Cimiento Tecnológico ✅
- ✅ Estructura de proyecto con Clean Architecture
- ✅ Configuración con variables de entorno
- ✅ Integración con Supabase
- ✅ Sistema de autenticación JWT
- ✅ Middleware de logging y CORS
- ✅ Documentación Swagger

### Fase 1 - MVP (En Progreso)
- ✅ Modelos de dominio (Usuarios, Tiendas, Productos, Órdenes)
- ✅ CRUD de usuarios
- ✅ CRUD de tiendas
- 🔄 CRUD de productos (pendiente)
- 🔄 Gestión de órdenes (pendiente)
- 🔄 Sistema de pagos (pendiente)

## Estructura de la Base de Datos

### Tablas Principales
- `users`: Usuarios del sistema
- `stores`: Tiendas/vendedores
- `products`: Catálogo de productos
- `orders`: Órdenes de compra
- `order_items`: Items de las órdenes
- `reviews`: Reseñas de productos
- `expenses`: Gastos de los vendedores
- `verification_documents`: Documentos de verificación

## Seguridad

- Autenticación JWT
- Autorización basada en roles
- Validación de entrada
- CORS configurado
- Variables de entorno para configuraciones sensibles

## Observabilidad

- Logging estructurado con Zerolog
- OpenTelemetry para trazabilidad (configurable)
- Health checks para monitoreo

## Contribuir

1. Fork el proyecto
2. Crear una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abrir un Pull Request

## Licencia

Este proyecto está bajo la Licencia MIT.