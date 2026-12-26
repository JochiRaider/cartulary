-- +goose Up
-- Every current incident membership has its member's workbook-preference
-- object, because creating a membership creates it. A member added before
-- that rule has none, and their read of it failed as not found. Each such
-- member gets one here, holding no home surface, with this step's time as
-- both timestamps: the object did not exist before. An object that exists is
-- left as it is, one that outlived its membership included.

-- Keep this step and membership creation on the same side of the cutover: no
-- membership is added while the missing objects are inserted.
LOCK TABLE public.incident_memberships IN SHARE MODE;
INSERT INTO public.user_workbook_preferences (incident_id, user_id, home_sheet_ref, created_at, updated_at)
SELECT member.incident_id, member.user_id, NULL, transaction_timestamp(), transaction_timestamp()
  FROM public.incident_memberships AS member
 WHERE NOT EXISTS (
       SELECT 1
         FROM public.user_workbook_preferences AS object
        WHERE object.incident_id = member.incident_id
          AND object.user_id = member.user_id
       );

-- +goose Down
-- The step inserts rows and changes no schema. A member's object that holds
-- no home surface is as valid before this step as after it, which is what an
-- incident's creator has always had, so the rollback changes nothing.
SELECT 1;
