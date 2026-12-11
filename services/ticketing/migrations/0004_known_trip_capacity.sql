-- FR15/FR16, NM-08: Core owns published capacity; Ticketing caches it by logical trip ID.
ALTER TABLE known_trips ADD COLUMN max_capacity INTEGER CHECK(max_capacity IS NULL OR max_capacity > 0);
