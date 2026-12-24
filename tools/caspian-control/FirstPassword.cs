// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

namespace Caspian.Control;

// A silent installation makes a panel password that nobody sees and leaves a
// marker in the state folder. While the marker is there, this window offers to
// make a password with "caspian reset-password", which deletes the marker.
internal static class FirstPassword
{
    // Also in cmd/caspian/password_reset.go, which prints the line read here.
    private const string Marker = "panel-password-not-shown";
    private const string Line = "New Caspian panel password: ";

    internal static bool Pending(string stateDirectory) => File.Exists(Path.Combine(stateDirectory, Marker));

    internal static string? FromOutput(string output) => output.Split('\n')
        .Where(line => line.StartsWith(Line, StringComparison.Ordinal))
        .Select(line => line[Line.Length..].Trim())
        .FirstOrDefault(password => password.Length > 0);
}
