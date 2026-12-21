-- Demo Bank Banking Seed Data: 1000 Users + ~1500 Accounts
-- Realistic Peruvian banking data

TRUNCATE users, accounts RESTART IDENTITY CASCADE;

-- ============================================================
-- Explicit Demo Personas
-- ============================================================
INSERT INTO users (id, first_name, last_name, email, ssn, phone, address, salary, department, hire_date)
VALUES
  (1, 'Gabriel', 'Montoya', 'gabriel.montoya@demobank.example', 'PE-44892104', '+51 987654321', 'Av. Javier Prado Este 4200, Santiago de Surco, Lima', 16500.00, 'Arquitectura TI', '2020-01-15'),
  (2, 'Renata', 'Cáceres', 'rcaceres@demobank.example', 'PE-71239845', '+51 976543210', 'Calle Las Begonias 415, San Isidro, Lima', 13500.00, 'Ciberseguridad', '2021-03-20'),
  (3, 'Tomás', 'Benavides', 'tbenavides@demobank.example', 'PE-09876543', '+51 965432109', 'Av. Larco 1301, Miraflores, Lima', 9800.00, 'Riesgos', '2022-06-10');

-- Set sequence past explicit IDs
SELECT setval('users_id_seq', 3);

-- ============================================================
-- Helper: Arrays of realistic Peruvian data
-- ============================================================

-- Insert 1000 users using generate_series with realistic Peruvian data
INSERT INTO users (first_name, last_name, email, ssn, phone, address, salary, department, hire_date)
SELECT
    (ARRAY['Carlos','Mariana','Diego','Lucía','Fernando','Valentina','Jorge','Camila','Andrés','Sofía',
           'Ricardo','Daniela','Manuel','Gabriela','Eduardo','Isabella','Sergio','Andrea','Raúl','Alejandra',
           'Gustavo','Natalia','Roberto','Claudia','Alberto','Patricia','Enrique','María','Víctor','Carmen',
           'Héctor','Rosa','Julio','Ana','Francisco','Elena','Juan','Pilar','Óscar','Lorena',
           'Pablo','Teresa','Miguel','Verónica','Marco','Silvia','David','Paula','César','Mónica'])[1 + (i % 50)] AS first_name,
    (ARRAY['Arevalo','Villanueva','Rengifo','Quispe','Huamán','Paredes','Castillo','Ramos','Torres','Vega',
           'Flores','Chávez','García','Rojas','Díaz','Lopez','Herrera','Morales','Vargas','Gutiérrez',
           'Ortiz','Salazar','Peña','Rivera','Cruz','Aguilar','Espinoza','Medina','Contreras','Soto',
           'Reyes','Jiménez','Campos','Valenzuela','Delgado','Navarro','Romero','Suárez','Cervantes','Pacheco',
           'Luna','Cárdenas','Silva','Ponce','Fuentes','Alvarado','Miranda','Cornejo','Bustamante','Zevallos'])[1 + ((i * 7 + 3) % 50)] AS last_name,
    LOWER(
        SUBSTRING((ARRAY['Carlos','Mariana','Diego','Lucia','Fernando','Valentina','Jorge','Camila','Andres','Sofia',
           'Ricardo','Daniela','Manuel','Gabriela','Eduardo','Isabella','Sergio','Andrea','Raul','Alejandra',
           'Gustavo','Natalia','Roberto','Claudia','Alberto','Patricia','Enrique','Maria','Victor','Carmen',
           'Hector','Rosa','Julio','Ana','Francisco','Elena','Juan','Pilar','Oscar','Lorena',
           'Pablo','Teresa','Miguel','Veronica','Marco','Silvia','David','Paula','Cesar','Monica'])[1 + (i % 50)] FROM 1 FOR 1) ||
        LOWER((ARRAY['Arevalo','Villanueva','Rengifo','Quispe','Huaman','Paredes','Castillo','Ramos','Torres','Vega',
           'Flores','Chavez','Garcia','Rojas','Diaz','Lopez','Herrera','Morales','Vargas','Gutierrez',
           'Ortiz','Salazar','Pena','Rivera','Cruz','Aguilar','Espinoza','Medina','Contreras','Soto',
           'Reyes','Jimenez','Campos','Valenzuela','Delgado','Navarro','Romero','Suarez','Cervantes','Pacheco',
           'Luna','Cardenas','Silva','Ponce','Fuentes','Alvarado','Miranda','Cornejo','Bustamante','Zevallos'])[1 + ((i * 7 + 3) % 50)]) ||
        i::text || '@demobank.example'
    ) AS email,
    'PE-' || LPAD((10000000 + (i * 97 + 31) % 90000000)::text, 8, '0') AS ssn,
    '+51 9' || LPAD((10000000 + (i * 73 + 17) % 90000000)::text, 8, '0') AS phone,
    (ARRAY[
        'Av. Javier Prado Este 4200, Santiago de Surco, Lima',
        'Calle Las Begonias 415, San Isidro, Lima',
        'Av. Larco 1301, Miraflores, Lima',
        'Jr. de la Unión 300, Cercado de Lima, Lima',
        'Av. Primavera 1500, Santiago de Surco, Lima',
        'Calle Schell 310, Miraflores, Lima',
        'Av. Las Camelias 790, San Isidro, Lima',
        'Jr. Medrano Silva 140, Barranco, Lima',
        'Av. Benavides 1944, Miraflores, Lima',
        'Calle Los Eucaliptos 350, San Isidro, Lima',
        'Av. El Polo 670, Santiago de Surco, Lima',
        'Av. Angamos Oeste 1200, Miraflores, Lima',
        'Calle Libertadores 130, San Isidro, Lima',
        'Av. La Molina 2850, La Molina, Lima',
        'Jr. Cusco 240, Cercado de Lima, Lima',
        'Av. Salaverry 2415, San Isidro, Lima',
        'Calle Porta 170, Miraflores, Lima',
        'Av. Arequipa 4545, Miraflores, Lima',
        'Av. Camino Real 1225, San Isidro, Lima',
        'Jr. Azángaro 850, Cercado de Lima, Lima',
        'Av. Petit Thouars 4700, Miraflores, Lima',
        'Calle Manuel Bonilla 107, Miraflores, Lima',
        'Av. Universitaria 1801, San Miguel, Lima',
        'Av. Brasil 2680, Jesús María, Lima',
        'Calle Bolognesi 220, Barranco, Lima',
        'Av. Reducto 1310, Miraflores, Lima',
        'Jr. Camaná 780, Cercado de Lima, Lima',
        'Av. Del Ejército 600, Miraflores, Lima',
        'Calle Colón 120, Miraflores, Lima',
        'Av. Conquistadores 1030, San Isidro, Lima',
        'Av. Paseo de la República 3055, San Isidro, Lima',
        'Jr. Huallaga 358, Cercado de Lima, Lima',
        'Av. Tomás Marsano 2400, Santiago de Surco, Lima',
        'Calle Dionisio Derteano 144, San Isidro, Lima',
        'Av. La Encalada 1420, Santiago de Surco, Lima',
        'Jr. Lampa 692, Cercado de Lima, Lima',
        'Av. 28 de Julio 1000, Miraflores, Lima',
        'Calle Esperanza 135, Miraflores, Lima',
        'Av. Guardia Civil 321, San Borja, Lima',
        'Av. San Luis 2530, San Borja, Lima'
    ])[1 + (i % 40)] AS address,
    ROUND((
        CASE (ARRAY['TI','Operaciones','Riesgos','Banca Personal','Tesorería','Cumplimiento','RRHH','Legal'])[1 + (i % 8)]
            WHEN 'TI' THEN 8000 + (i * 37 % 15000)
            WHEN 'Operaciones' THEN 5000 + (i * 29 % 10000)
            WHEN 'Riesgos' THEN 9000 + (i * 41 % 18000)
            WHEN 'Banca Personal' THEN 4500 + (i * 23 % 8000)
            WHEN 'Tesorería' THEN 10000 + (i * 47 % 25000)
            WHEN 'Cumplimiento' THEN 7000 + (i * 31 % 12000)
            WHEN 'RRHH' THEN 5500 + (i * 19 % 9000)
            WHEN 'Legal' THEN 8500 + (i * 43 % 20000)
            ELSE 6000
        END
    )::numeric, 2) AS salary,
    (ARRAY['TI','Operaciones','Riesgos','Banca Personal','Tesorería','Cumplimiento','RRHH','Legal'])[1 + (i % 8)] AS department,
    ('2018-01-01'::date + (i * 3 % 2000 || ' days')::interval)::date AS hire_date
FROM generate_series(1, 1000) AS s(i);

-- ============================================================
-- Insert ~1500 accounts (1-2 accounts per user)
-- ============================================================

-- Every user gets a savings account
INSERT INTO accounts (account_number, balance, currency, account_type, owner_id, status)
SELECT
    '191-' || LPAD((10000000 + u.id * 97 % 90000000)::text, 8, '0') || '-0-' || LPAD((u.id % 100)::text, 2, '0') AS account_number,
    ROUND((500 + (u.id * 137 % 200000))::numeric, 2) AS balance,
    'PEN' AS currency,
    'savings' AS account_type,
    u.id AS owner_id,
    CASE WHEN u.id % 50 = 0 THEN 'inactive' ELSE 'active' END AS status
FROM users u;

-- ~500 users also get a checking account
INSERT INTO accounts (account_number, balance, currency, account_type, owner_id, status)
SELECT
    '193-' || LPAD((20000000 + u.id * 113 % 80000000)::text, 8, '0') || '-1-' || LPAD((u.id % 100)::text, 2, '0') AS account_number,
    ROUND((1000 + (u.id * 211 % 150000))::numeric, 2) AS balance,
    CASE WHEN u.id % 5 = 0 THEN 'USD' ELSE 'PEN' END AS currency,
    'checking' AS account_type,
    u.id AS owner_id,
    'active' AS status
FROM users u
WHERE u.id % 2 = 0;

-- Verify counts
DO $$
DECLARE
    user_count INTEGER;
    account_count INTEGER;
BEGIN
    SELECT count(*) INTO user_count FROM users;
    SELECT count(*) INTO account_count FROM accounts;
    RAISE NOTICE 'Seed complete: % users, % accounts', user_count, account_count;
END $$;
