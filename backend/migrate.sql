-- 隐藏一些系统账号，主要在贡献者筛选时排除这些账号
update `users` set `is_hidden` = 1 where username = "root";
update `users` set `is_hidden` = 1 where username = "jenkins";
update `users` set `is_hidden` = 1 where username = "ghost";

