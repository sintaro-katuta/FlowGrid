<script>
  import '#src/app.css';
  import Header from '#src/components/Header.svelte';
  import Sidebar from '#src/components/Sidebar.svelte';
  import DashboardCard from '#src/components/DashboardCard.svelte';
  import ProjectCard from '#src/components/ProjectCard.svelte';

  const team = {
    name: 'チーム運営'
  };
</script>

<Header />

<div class="flex flex-row">
  <Sidebar />

  <div class="flex-1 p-5">
    <h1 class="text-3xl font-bold p-5">{team.name}</h1>

    <div class="w-full flex gap-5">
      <DashboardCard title="新規タスク" count="3" diff="前月比+1" />
      <DashboardCard title="進行中タスク" count="15" diff="前月比+1" />
      <DashboardCard title="完了タスク" count="15" diff="前月比+1" />
    </div>

    <div class="card w-full border border-gray-300 shadow my-12">
      <div class="card-body">
        <div class="card-title">進行中プロジェクト</div>
        <div class="flex flex-col gap-5">
          <ProjectCard project="ECサイトフロントエンド" progress="65" method="アジャイル" />
        </div>
      </div>
    </div>
  </div>
</div>
