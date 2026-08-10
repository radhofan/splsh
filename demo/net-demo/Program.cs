using demo_backend_2.Controllers;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddControllers();
builder.Services.AddEndpointsApiExplorer();

var app = builder.Build();

app.UseAuthorization();
app.MapControllers();

Console.WriteLine("=================================================");
Console.WriteLine(" Splsh .NET Web API Demo Application");
Console.WriteLine(" .NET Version:  " + Environment.Version);
Console.WriteLine(" DOTNET_ROOT:   " + Environment.GetEnvironmentVariable("DOTNET_ROOT"));
Console.WriteLine("=================================================");

app.Run();
