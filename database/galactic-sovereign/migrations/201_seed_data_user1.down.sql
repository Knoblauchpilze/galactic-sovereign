
-- fleets
DELETE FROM fleet_event
WHERE fleet IN (
	SELECT f.id FROM fleet AS f
		INNER JOIN planet AS p ON p.id = f.source
		WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM fleet_flight
WHERE fleet IN (
	SELECT f.id FROM fleet AS f
		INNER JOIN planet AS p ON p.id = f.source
		WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM fleet_destination
WHERE fleet IN (
	SELECT f.id FROM fleet AS f
		INNER JOIN planet AS p ON p.id = f.source
		WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM fleet_resource
WHERE fleet IN (
	SELECT f.id FROM fleet AS f
		INNER JOIN planet AS p ON p.id = f.source
		WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM fleet_ship
WHERE fleet IN (
	SELECT f.id FROM fleet AS f
		INNER JOIN planet AS p ON p.id = f.source
		WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM fleet AS f
USING planet AS p
WHERE p.id = f.source
  AND p.player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5';

-- ship actions
DELETE FROM ship_action
WHERE planet IN (
	SELECT id FROM planet WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);

-- building actions
DELETE FROM building_action_resource_storage
WHERE action IN (
	SELECT building_action.id
	FROM building_action
	JOIN planet ON planet.id = building_action.planet
	WHERE planet.player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM building_action_resource_production
WHERE action IN (
	SELECT building_action.id
	FROM building_action
	JOIN planet ON planet.id = building_action.planet
	WHERE planet.player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM building_action_cost
WHERE action IN (
	SELECT building_action.id
	FROM building_action
	JOIN planet ON planet.id = building_action.planet
	WHERE planet.player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);
DELETE FROM building_action
WHERE planet IN (
	SELECT id FROM planet WHERE player = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5'
);

-- planet colony
DELETE FROM planet_ship WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';
DELETE FROM planet_building WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';
DELETE FROM planet_resource_storage WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';
DELETE FROM planet_resource_production WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';
DELETE FROM planet_resource WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';

DELETE FROM planet_coordinate WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';
DELETE FROM homeworld WHERE planet = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';
DELETE FROM planet WHERE id = '110cdf6f-2103-4e34-924f-fd57eb87ea3e';

-- planet homeworld
DELETE FROM planet_ship WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';
DELETE FROM planet_building WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';
DELETE FROM planet_resource_storage WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';
DELETE FROM planet_resource_production WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';
DELETE FROM planet_resource WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';

DELETE FROM planet_coordinate WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';
DELETE FROM homeworld WHERE planet = '167bd268-6ae7-4cf4-a359-9534beabfeff';
DELETE FROM planet WHERE id = '167bd268-6ae7-4cf4-a359-9534beabfeff';

-- user1 -> haha
DELETE FROM player WHERE id = '92a686c0-9a0a-4bc3-aa1b-9a57ed7f09d5';
