// EF Core model + DbContext. EF Core migrations are the .NET equivalent of
// golang-migrate / Alembic, but DRIVEN BY THE MODEL: you change these C# classes,
// then run `dotnet ef migrations add <Name>` and EF DIFFS the model against the last
// migration to generate the up/down code for you.
//
// Workflow:
//   dotnet ef migrations add CreateVms     # scaffold a migration from model changes
//   dotnet ef database update              # apply pending migrations
//   dotnet ef migrations remove            # undo the last (unapplied) scaffold
using Microsoft.EntityFrameworkCore;

namespace ApiTypes.Migrations;

public class VM
{
    public string Id { get; set; } = "";
    public string Name { get; set; } = "";
    public int Vcpus { get; set; }
    public string Status { get; set; } = "running"; // added in the 2nd migration
}

public class AppDb(DbContextOptions<AppDb> options) : DbContext(options)
{
    public DbSet<VM> Vms => Set<VM>();

    protected override void OnModelCreating(ModelBuilder b)
    {
        b.Entity<VM>(e =>
        {
            e.ToTable("vms");
            e.HasKey(v => v.Id);
            // Postgres generates the id from a sequence, matching the other languages.
            e.Property(v => v.Id).HasDefaultValueSql("'vm-' || nextval('vm_id_seq')");
            e.Property(v => v.Name).IsRequired();
            e.Property(v => v.Status).HasDefaultValue("running");
        });
    }
}
