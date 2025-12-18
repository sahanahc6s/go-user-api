Reasoning and Design Decisions

-> The main objective of this project was to build a simple Go backend service to manage users and calculate age based on date of birth.

-> I followed a layered architecture to keep responsibilities clearly separated. The handler layer manages HTTP requests and responses, the service layer contains business logic, and the repository layer handles database operations.

-> The database stores only name and date of birth. Age is not stored because it changes over time. Instead, age is calculated dynamically in the service layer using Go’s time package whenever user data is retrieved.

-> SQLC was used to generate type-safe database access code from SQL queries. This helps avoid runtime SQL errors and keeps database logic clean and predictable.

-> PostgreSQL was selected as the database since it is reliable and commonly used in backend systems. Database schema was applied using simple SQL migration files, which was sufficient for this task.

-> GoFiber was used as the web framework because it is lightweight, fast, and easy to work with for building REST APIs.

-> Input validation was handled using go-playground validator to ensure required fields such as name and date of birth are provided in requests.

-> Logging was implemented using Uber Zap to capture important request details. Middleware was added to generate a unique request ID and log request duration for better debugging and traceability.

-> Environment variables were used for database configuration to keep sensitive information out of the code and allow easier configuration across environments.

-> Overall, the focus was on writing clean, readable, and maintainable code while meeting all functional requirements without unnecessary complexity.
