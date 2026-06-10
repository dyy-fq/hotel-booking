-- Paris - Le Grand Lumière
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-001-paris-s1', 'h-001-paris', '101', 'single', 1, 250.00, 'USD', '["wifi","minibar","safe","tv"]', 'active'),
('r-002-paris-d1', 'h-001-paris', '201', 'double', 2, 380.00, 'USD', '["wifi","minibar","safe","tv","balcony"]', 'active'),
('r-003-paris-su1', 'h-001-paris', '301', 'suite', 3, 650.00, 'USD', '["wifi","minibar","safe","tv","balcony","jacuzzi","living_room"]', 'active'),
('r-004-paris-dx1', 'h-001-paris', '401', 'deluxe', 2, 520.00, 'USD', '["wifi","minibar","safe","tv","balcony","city_view"]', 'active');

-- Tokyo - Sakura Heights
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-005-tokyo-s1', 'h-002-tokyo', '1001', 'single', 1, 180.00, 'USD', '["wifi","minibar","safe","tv"]', 'active'),
('r-006-tokyo-d1', 'h-002-tokyo', '1101', 'double', 2, 280.00, 'USD', '["wifi","minibar","safe","tv","city_view"]', 'active'),
('r-007-tokyo-su1', 'h-002-tokyo', '1201', 'suite', 3, 480.00, 'USD', '["wifi","minibar","safe","tv","city_view","living_room"]', 'active');

-- New York - Manhattan Grand
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-008-nyc-s1', 'h-003-newyork', '501', 'single', 1, 320.00, 'USD', '["wifi","minibar","safe","tv"]', 'active'),
('r-009-nyc-d1', 'h-003-newyork', '601', 'double', 2, 450.00, 'USD', '["wifi","minibar","safe","tv","city_view"]', 'active'),
('r-010-nyc-su1', 'h-003-newyork', '701', 'suite', 4, 850.00, 'USD', '["wifi","minibar","safe","tv","city_view","living_room","kitchen"]', 'active'),
('r-011-nyc-dx1', 'h-003-newyork', '801', 'deluxe', 2, 600.00, 'USD', '["wifi","minibar","safe","tv","park_view","balcony"]', 'active');

-- London - Kensington Royal
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-012-london-s1', 'h-004-london', '10', 'single', 1, 200.00, 'USD', '["wifi","minibar","safe","tv"]', 'active'),
('r-013-london-d1', 'h-004-london', '20', 'double', 2, 320.00, 'USD', '["wifi","minibar","safe","tv","park_view"]', 'active'),
('r-014-london-su1', 'h-004-london', '30', 'suite', 3, 550.00, 'USD', '["wifi","minibar","safe","tv","park_view","fireplace"]', 'active');

-- Bangkok - Riverside Orchid
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-015-bangkok-s1', 'h-005-bangkok', 'A101', 'single', 1, 90.00, 'USD', '["wifi","minibar","safe","tv"]', 'active'),
('r-016-bangkok-d1', 'h-005-bangkok', 'A201', 'double', 2, 150.00, 'USD', '["wifi","minibar","safe","tv","river_view"]', 'active'),
('r-017-bangkok-su1', 'h-005-bangkok', 'A301', 'suite', 3, 280.00, 'USD', '["wifi","minibar","safe","tv","river_view","balcony","jacuzzi"]', 'active'),
('r-018-bangkok-dx1', 'h-005-bangkok', 'A401', 'deluxe', 2, 200.00, 'USD', '["wifi","minibar","safe","tv","river_view","pool_access"]', 'active');

-- Dubai - Golden Sands Palace
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-019-dubai-s1', 'h-006-dubai', 'P101', 'single', 1, 400.00, 'USD', '["wifi","minibar","safe","tv","beach_access"]', 'active'),
('r-020-dubai-d1', 'h-006-dubai', 'P201', 'double', 2, 600.00, 'USD', '["wifi","minibar","safe","tv","ocean_view","beach_access"]', 'active'),
('r-021-dubai-su1', 'h-006-dubai', 'P301', 'suite', 4, 1200.00, 'USD', '["wifi","minibar","safe","tv","ocean_view","private_pool","butler"]', 'active');

-- Sydney - Harbour View
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-022-sydney-s1', 'h-007-sydney', '201', 'single', 1, 220.00, 'USD', '["wifi","minibar","safe","tv"]', 'active'),
('r-023-sydney-d1', 'h-007-sydney', '301', 'double', 2, 350.00, 'USD', '["wifi","minibar","safe","tv","harbour_view"]', 'active'),
('r-024-sydney-su1', 'h-007-sydney', '401', 'suite', 3, 580.00, 'USD', '["wifi","minibar","safe","tv","harbour_view","balcony"]', 'active');

-- Rome - Villa Roma Imperiale
INSERT INTO rooms (id, hotel_id, room_number, type, capacity, price_per_night, currency, amenities, status) VALUES
('r-025-rome-s1', 'h-008-rome', '1A', 'single', 1, 130.00, 'USD', '["wifi","safe","tv"]', 'active'),
('r-026-rome-d1', 'h-008-rome', '2A', 'double', 2, 200.00, 'USD', '["wifi","safe","tv","garden_view"]', 'active'),
('r-027-rome-su1', 'h-008-rome', '3A', 'suite', 3, 350.00, 'USD', '["wifi","minibar","safe","tv","garden_view","antique_furnishings"]', 'active'),
('r-028-rome-dx1', 'h-008-rome', '4A', 'deluxe', 2, 280.00, 'USD', '["wifi","minibar","safe","tv","colosseum_view"]', 'active');
