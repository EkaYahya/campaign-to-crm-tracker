INSERT INTO leads (id,brand,name,whatsapp,utm_source,utm_medium,utm_campaign,utm_content,utm_term,created_at)
VALUES
 ('00000000-0000-4000-8000-000000000001','Kopi Reka','Nadia Putri','628123456701','meta','paid_social','demo_kemitraan','video_a','franchise',now()-interval '3 days'),
 ('00000000-0000-4000-8000-000000000002','Kopi Reka','Rizky Pratama','628123456702','google','search','demo_kemitraan','headline_b','kemitraan kopi',now()-interval '2 days'),
 ('00000000-0000-4000-8000-000000000003','Kopi Reka','Sinta Maharani','628123456703','meta','paid_social','demo_kemitraan','video_b','',now()-interval '1 day')
ON CONFLICT DO NOTHING;
INSERT INTO sync_jobs (lead_id,status,attempts,sent_at)
SELECT id,'Sent',1,now() FROM leads WHERE id IN
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000003')
ON CONFLICT (lead_id) DO NOTHING;
INSERT INTO crm_records (lead_id,ae_name,status)
VALUES
 ('00000000-0000-4000-8000-000000000001','Alya Putri','Deal'),
 ('00000000-0000-4000-8000-000000000002','Bima Prakoso','Dihubungi'),
 ('00000000-0000-4000-8000-000000000003','Alya Putri','Baru')
ON CONFLICT (lead_id) DO NOTHING;
