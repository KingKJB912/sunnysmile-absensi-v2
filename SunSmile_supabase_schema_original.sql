-- ARSIP: skema desain awal (sebelum revisi). Skema aktif: sunnysmile-go_Embeded/migrations/.
-- WARNING: This schema is for context only and is not meant to be run.
-- Table order and constraints may not be valid for execution.

CREATE TABLE public.employee (
  uid bigint NOT NULL,
  name text NOT NULL,
  absence_count integer DEFAULT 0,
  days_worked integer DEFAULT 0,
  phone_number text,
  card_exists boolean DEFAULT false,
  CONSTRAINT employee_pkey PRIMARY KEY (uid)
);
CREATE TABLE public.organization (
  org_key bigint NOT NULL,
  org_id bigint,
  org_membership text,
  uid bigint,
  CONSTRAINT organization_pkey PRIMARY KEY (org_key),
  CONSTRAINT organization_uid_fkey FOREIGN KEY (uid) REFERENCES public.employee(uid)
);
CREATE TABLE public.schedule (
  sched_id bigint NOT NULL,
  uid bigint,
  name text,
  sched_date date,
  presency_status boolean DEFAULT false,
  CONSTRAINT schedule_pkey PRIMARY KEY (sched_id),
  CONSTRAINT schedule_uid_fkey FOREIGN KEY (uid) REFERENCES public.employee(uid)
);
CREATE TABLE public.request (
  req_id bigint NOT NULL,
  sched_id bigint,
  name text,
  request_date date,
  CONSTRAINT request_pkey PRIMARY KEY (req_id),
  CONSTRAINT request_sched_id_fkey FOREIGN KEY (sched_id) REFERENCES public.schedule(sched_id)
);
