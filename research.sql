-- top players by by reception percentage and their QB
select 
    PlayerName,
    Pos,
    Team,
    TotalPoints,
    ReceptionPercentage,
    (select PlayerName from "2025" as i where i.Team = c.Team and Pos = 'QB' order by TotalPoints desc limit 1) as team_qb
from "2025" as c
where TotalPoints > 180
order by ReceptionPercentage desc;

-- best players
select 
    PlayerName,
    Pos,
    Team,
    TotalPoints,
    ReceptionPercentage,
    (select PlayerName from "2025" as i where i.Team = c.Team and Pos = 'QB' order by TotalPoints desc limit 1) as team_qb
from "2025" as c
where Pos is not 'QB'
order by TotalPoints desc;

-- best QB by poinst to WR or TE
select 
    c.Team as team,
    (select PlayerName from "2025" as i where i.Team = c.Team and Pos = 'QB' order by TotalPoints desc limit 1) as team_qb,
    count(*) players_within_threshold,
    avg(c.TotalPoints) as avg_total_points
from "2025" as c
where 
    Pos is not 'QB'
    and Pos is not 'RB'
    and TotalPoints > 200
group by team_qb
order by players_within_threshold, avg_total_points desc;

-- best QB count of players above score threshold
select 
    c.Team as team,
    (select PlayerName from "2025" as i where i.Team = c.Team and Pos = 'QB' order by TotalPoints desc limit 1) as team_qb,
    count(*) players_within_threshold,
    avg(c.TotalPoints) as avg_total_points
from "2025" as c
where 
    Pos is not 'QB'
    and TotalPoints > 200
group by team_qb
order by players_within_threshold desc;

-- avg points per player over past 3 years (most recent)
select 
    c.PlayerName,
    (c.TotalPoints + l.TotalPoints + ll.TotalPoints) / 3 as avg_points_per_year
from "2025" as c
join "2024" as l on c.PlayerName = l.PlayerName
join "2023" as ll on c.PlayerName = ll.PlayerName
and c.Pos is not 'QB'
order by avg_points_per_year desc;


-- avg points per player over past 3 years (offset -1 recent)
select 
    c.PlayerName,
    (c.TotalPoints + l.TotalPoints + ll.TotalPoints) / 3 as avg_points_per_year
from "2024" as c
join "2023" as l on c.PlayerName = l.PlayerName
join "2022" as ll on c.PlayerName = ll.PlayerName
and c.Pos is not 'QB'
order by avg_points_per_year desc;


-- avg points per player over past 3 years (offset -2 recent)
select 
    c.PlayerName,
    (c.TotalPoints + l.TotalPoints + ll.TotalPoints) / 3 as avg_points_per_year
from "2023" as c
join "2022" as l on c.PlayerName = l.PlayerName
join "2021" as ll on c.PlayerName = ll.PlayerName
and c.Pos is not 'QB'
order by avg_points_per_year desc;

-- avg points per player over past 3 years (offset -3 recent)
select 
    c.PlayerName,
    (c.TotalPoints + l.TotalPoints + ll.TotalPoints) / 3 as avg_points_per_year
from "2022" as c
join "2021" as l on c.PlayerName = l.PlayerName
join "2020" as ll on c.PlayerName = ll.PlayerName
and c.Pos is not 'QB'
order by avg_points_per_year desc;

