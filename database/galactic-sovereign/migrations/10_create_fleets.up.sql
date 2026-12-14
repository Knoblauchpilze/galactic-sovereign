
CREATE TABLE fleet(
  id UUID NOT NULL,
  source UUID NOT NULL,
  mission TEXT NOT NULL CHECK (mission IN ('COLONIZE', 'TRANSPORT')),
  created_at TIMESTAMP WITH TIME ZONE NOT NULL,
  updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
  version INTEGER DEFAULT 0,
  PRIMARY KEY (id),
  FOREIGN KEY (source) REFERENCES planet(id)
);

CREATE TABLE fleet_ship(
  fleet UUID NOT NULL,
  ship UUID NOT NULL,
  count INTEGER NOT NULL,
  FOREIGN KEY (fleet) REFERENCES fleet(id),
  FOREIGN KEY (ship) REFERENCES ship(id),
  UNIQUE (fleet, ship)
);

CREATE TABLE fleet_resource(
  fleet UUID NOT NULL,
  resource UUID NOT NULL,
  amount NUMERIC(15, 5) NOT NULL,
  FOREIGN KEY (fleet) REFERENCES fleet(id),
  FOREIGN KEY (resource) REFERENCES resource(id),
  UNIQUE (fleet, resource)
);

CREATE INDEX fleet_ship_fleet_index ON fleet_ship(fleet);


CREATE TABLE fleet_destination(
  fleet UUID NOT NULL,
  galaxy INTEGER NOT NULL,
  solar_system INTEGER NOT NULL,
  position INTEGER NOT NULL,
  planet UUID,
  FOREIGN KEY (fleet) REFERENCES fleet(id),
  FOREIGN KEY (planet) REFERENCES planet(id),
  UNIQUE (fleet)
);

CREATE INDEX fleet_destination_fleet_index ON fleet_destination(fleet);

CREATE TABLE fleet_flight(
  fleet UUID NOT NULL,
  arrival_at TIMESTAMP WITH TIME ZONE NOT NULL,
  return_at TIMESTAMP WITH TIME ZONE NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('OUTBOUND', 'RETURNING')),
  FOREIGN KEY (fleet) REFERENCES fleet(id),
  UNIQUE (fleet)
);

CREATE TABLE fleet_event(
  fleet UUID NOT NULL,
  next_event_at TIMESTAMP WITH TIME ZONE NOT NULL,
  event_type TEXT NOT NULL CHECK (event_type IN ('ARRIVAL', 'RETURN')),
  FOREIGN KEY (fleet) REFERENCES fleet(id),
  UNIQUE (fleet)
);

