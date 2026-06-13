<# 
AI/context notes:
- Purpose: fast Windows 11 cleanup/debloat/RAM trim script for personal machines.
- Safety boundary: do not touch Riot Vanguard/Riot processes; do not delete protected roots.
- Default mode is fast. Expensive tasks are controlled by the switches below.
- Uses only stock Windows/PowerShell tools. Missing apps, folders, services, and tools are skipped.
#>

$ErrorActionPreference = 'SilentlyContinue'

# These are set by the CLI prompt at runtime.
$CreateRestorePoint = $false       # Deep mode: slow and often rate-limited by Windows.
$RunWingetCleanup = $false         # Deep mode: useful on fresh installs, but winget can be slow.
$RunComponentCleanup = $false      # Deep mode: DISM StartComponentCleanup can take minutes.
$DeepMode = $false
$CleanupMode = 'Fast'

$ScriptName = 'Trim Windows RAM'
$LogPath = Join-Path $env:USERPROFILE 'Desktop\Trim-Windows-RAM.log'
$VanguardProcessRegex = '^(vgtray|vgc|RiotClientServices|RiotClientUx|RiotClientUxRender)$'
$WorkingSetSkipRegex = '^(vgtray|vgc|RiotClientServices|RiotClientUx|RiotClientUxRender|System|Idle|Memory Compression)$'
$script:StepNumber = 0
$script:TotalSteps = 7

function Assert-Admin {
  $principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
  if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Start-Process -FilePath 'powershell.exe' -ArgumentList @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "`"$PSCommandPath`"") -Verb RunAs
    exit
  }
}

function Write-UiLine {
  param(
    [int]$Width = 78,
    [ConsoleColor]$Color = 'DarkGray'
  )
  Write-Host ('=' * $Width) -ForegroundColor $Color
}

function Write-Info {
  param([Parameter(Mandatory = $true)][string]$Message)
  Write-Host ("[INFO] {0}" -f $Message) -ForegroundColor Cyan
}

function Write-Ok {
  param([Parameter(Mandatory = $true)][string]$Message)
  Write-Host ("[ OK ] {0}" -f $Message) -ForegroundColor Green
}

function Write-Warn {
  param([Parameter(Mandatory = $true)][string]$Message)
  Write-Host ("[WARN] {0}" -f $Message) -ForegroundColor Yellow
}

function Write-Bad {
  param([Parameter(Mandatory = $true)][string]$Message)
  Write-Host ("[FAIL] {0}" -f $Message) -ForegroundColor Red
}

function Write-Banner {
  Clear-Host
  try { $host.UI.RawUI.WindowTitle = $ScriptName } catch {}

  Write-Host ''
  Write-UiLine -Color DarkCyan
  Write-Host '  TRIM WINDOWS RAM' -ForegroundColor White
  Write-Host '  Windows cleanup, debloat, cache clear, and RAM trim' -ForegroundColor Cyan
  Write-UiLine -Color DarkCyan
  Write-Host ''
  Write-Host '  Vanguard/Riot protection: ENABLED' -ForegroundColor Green
  Write-Host '  Tools used: stock Windows + PowerShell only' -ForegroundColor DarkGray
  Write-Host ''
}

function Write-ModeCard {
  param(
    [Parameter(Mandatory = $true)][string]$Number,
    [Parameter(Mandatory = $true)][string]$Title,
    [Parameter(Mandatory = $true)][string]$Details,
    [ConsoleColor]$Color = 'White'
  )

  Write-Host ("  [{0}] " -f $Number) -NoNewline -ForegroundColor DarkGray
  Write-Host $Title -ForegroundColor $Color
  Write-Host ("      {0}" -f $Details) -ForegroundColor DarkGray
}

function Write-Step {
  param([Parameter(Mandatory = $true)][string]$Message)
  $script:StepNumber++
  Write-Host ""
  Write-UiLine -Color DarkGray
  Write-Host ("[{0}] Step {1}/{2}: {3}" -f (Get-Date -Format 'HH:mm:ss'), $script:StepNumber, $script:TotalSteps, $Message) -ForegroundColor Magenta
  Write-UiLine -Color DarkGray
}

function Stop-Logging {
  try {
    Stop-Transcript | Out-Null
    Write-Ok "Log written to: $LogPath"
  } catch {}
}

function Exit-Cleanly {
  param(
    [string]$Message = 'Cleanup complete.',
    [string]$SubMessage = 'Review the table above, finish Disk Cleanup if it opened, then close this window.'
  )

  Stop-Logging
  Write-Host ''
  Write-UiLine -Color DarkCyan
  Write-Host ("  {0}" -f $Message) -ForegroundColor Green
  if (-not [string]::IsNullOrWhiteSpace($SubMessage)) {
    Write-Host ("  {0}" -f $SubMessage) -ForegroundColor Cyan
  }
  Write-UiLine -Color DarkCyan
  Pause
  exit
}

function Invoke-ProcessWithHeartbeat {
  param(
    [Parameter(Mandatory = $true)][string]$FilePath,
    [string[]]$ArgumentList = @(),
    [Parameter(Mandatory = $true)][string]$Label,
    [int]$IntervalSeconds = 10,
    [int]$TimeoutSeconds = 0,
    [string[]]$ExtraProcessNamesToStopOnTimeout = @()
  )

  Write-Info "$Label started"
  if ($TimeoutSeconds -gt 0) {
    Write-Warn "$Label timeout: ${TimeoutSeconds}s. If it does not finish, it will be stopped and the script will continue."
  }

  $started = Get-Date
  $stdoutPath = Join-Path $env:TEMP ("{0}-{1}.out.log" -f $Label.Replace(' ', '-'), [guid]::NewGuid())
  $stderrPath = Join-Path $env:TEMP ("{0}-{1}.err.log" -f $Label.Replace(' ', '-'), [guid]::NewGuid())

  try {
    $process = Start-Process -FilePath $FilePath -ArgumentList $ArgumentList -RedirectStandardOutput $stdoutPath -RedirectStandardError $stderrPath -PassThru -WindowStyle Hidden -ErrorAction Stop
  } catch {
    Write-Bad "$Label could not start."
    return $false
  }

  $lastPercent = $null
  while (-not $process.HasExited) {
    Start-Sleep -Seconds $IntervalSeconds
    $process.Refresh()
    $elapsed = [int]((Get-Date) - $started).TotalSeconds

    if (($TimeoutSeconds -gt 0) -and ($elapsed -ge $TimeoutSeconds)) {
      Write-Warn "$Label exceeded timeout after ${elapsed}s. Stopping it and continuing."
      try {
        Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue
      } catch {}

      foreach ($processName in $ExtraProcessNamesToStopOnTimeout) {
        Get-Process -Name $processName -ErrorAction SilentlyContinue | Where-Object {
          try { $_.StartTime -ge $started } catch { $false }
        } | Stop-Process -Force -ErrorAction SilentlyContinue
      }

      try { Remove-Item -LiteralPath $stdoutPath, $stderrPath -Force -ErrorAction SilentlyContinue } catch {}
      return $false
    }

    $combinedOutput = ''
    try {
      if (Test-Path -LiteralPath $stdoutPath) { $combinedOutput += Get-Content -LiteralPath $stdoutPath -Raw -ErrorAction SilentlyContinue }
      if (Test-Path -LiteralPath $stderrPath) { $combinedOutput += Get-Content -LiteralPath $stderrPath -Raw -ErrorAction SilentlyContinue }
    } catch {}

    $percentMatches = [regex]::Matches($combinedOutput, '(\d{1,3}(?:\.\d+)?)\s*%')
    if ($percentMatches.Count -gt 0) {
      $lastPercent = $percentMatches[$percentMatches.Count - 1].Groups[1].Value
      Write-Info "$Label still running... ${elapsed}s elapsed, latest progress: $lastPercent%"
    } else {
      Write-Info "$Label still running... ${elapsed}s elapsed, no percentage reported by tool"
    }
  }

  $total = [int]((Get-Date) - $started).TotalSeconds
  $finalProgress = if ($lastPercent) { ", latest progress: $lastPercent%" } else { '' }
  if ($process.ExitCode -eq 0) {
    Write-Ok "$Label finished in ${total}s$finalProgress."
  } else {
    Write-Warn "$Label finished in ${total}s with exit code $($process.ExitCode)$finalProgress."
  }

  try { Remove-Item -LiteralPath $stdoutPath, $stderrPath -Force -ErrorAction SilentlyContinue } catch {}
  return ($process.ExitCode -eq 0)
}

function Read-YesNo {
  param(
    [Parameter(Mandatory = $true)][string]$Question,
    [bool]$Default = $false
  )

  $suffix = if ($Default) { '[Y/n]' } else { '[y/N]' }
  while ($true) {
    Write-Host ''
    Write-Host ("? {0} " -f $Question) -NoNewline -ForegroundColor White
    $answer = (Read-Host $suffix).Trim().ToLower()
    if ([string]::IsNullOrWhiteSpace($answer)) {
      return $Default
    }
    if ($answer -in @('y', 'yes')) {
      return $true
    }
    if ($answer -in @('n', 'no')) {
      return $false
    }
    Write-Warn "Please type y or n."
  }
}

function Select-CleanupMode {
  Write-Host ""
  Write-UiLine -Color DarkCyan
  Write-Host '  Choose Your Cleanup Run' -ForegroundColor White
  Write-UiLine -Color DarkCyan
  Write-Host ""
  Write-ModeCard -Number '1' -Title 'Fast cleanup' -Details 'Best for regular use. Settings, app cleanup, caches, RAM trim.' -Color Green
  Write-Host ""
  Write-ModeCard -Number '2' -Title 'Full cleanup' -Details 'Fresh-install grade. Adds winget, DISM cleanup, optional restore point, Disk Cleanup UI.' -Color Cyan
  Write-Host ""
  Write-ModeCard -Number '3' -Title 'Restore cleanup only' -Details 'Deletes restore points/shadow copies after you confirm with DELETE.' -Color Yellow
  Write-Host ""

  while ($true) {
    Write-Host "Select 1, 2, or 3: " -NoNewline -ForegroundColor White
    $choice = (Read-Host).Trim()
    switch ($choice) {
      '1' {
        $script:CleanupMode = 'Fast'
        $script:DeepMode = $false
        $script:CreateRestorePoint = $false
        $script:RunWingetCleanup = $false
        $script:RunComponentCleanup = $false
        $script:TotalSteps = 7
        Write-Ok "Mode selected: Fast cleanup"
        return
      }
      '2' {
        $script:CleanupMode = 'Full'
        $script:DeepMode = $true
        $script:CreateRestorePoint = $false
        $script:RunWingetCleanup = $true
        $script:RunComponentCleanup = $true
        $script:TotalSteps = 11
        Write-Ok "Mode selected: Full cleanup"
        return
      }
      '3' {
        $script:CleanupMode = 'RestoreCleanup'
        $script:DeepMode = $false
        $script:TotalSteps = 1
        Write-Ok "Mode selected: Restore cleanup only"
        return
      }
      default {
        Write-Warn "Please type 1, 2, or 3."
      }
    }
  }
}

function Set-DwordValue {
  param(
    [Parameter(Mandatory = $true)][string]$Path,
    [Parameter(Mandatory = $true)][string]$Name,
    [Parameter(Mandatory = $true)][int]$Value
  )

  if (-not (Test-Path -LiteralPath $Path)) {
    New-Item -Path $Path -Force | Out-Null
  }

  New-ItemProperty -Path $Path -Name $Name -Value $Value -PropertyType DWord -Force | Out-Null
}

function Get-SystemDriveFreeGB {
  try {
    $drive = Get-PSDrive -Name $env:SystemDrive.TrimEnd(':') -ErrorAction Stop
    return [math]::Round($drive.Free / 1GB, 2)
  } catch {
    return $null
  }
}

function Get-MemorySnapshot {
  try {
    if (-not ('MemoryStatus.NativeMethods' -as [type])) {
      Add-Type @"
using System;
using System.Runtime.InteropServices;
namespace MemoryStatus {
  public static class NativeMethods {
    [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Auto)]
    public class MEMORYSTATUSEX {
      public uint dwLength = (uint)Marshal.SizeOf(typeof(MEMORYSTATUSEX));
      public uint dwMemoryLoad;
      public ulong ullTotalPhys;
      public ulong ullAvailPhys;
      public ulong ullTotalPageFile;
      public ulong ullAvailPageFile;
      public ulong ullTotalVirtual;
      public ulong ullAvailVirtual;
      public ulong ullAvailExtendedVirtual;
    }

    [DllImport("kernel32.dll", CharSet = CharSet.Auto, SetLastError = true)]
    public static extern bool GlobalMemoryStatusEx([In, Out] MEMORYSTATUSEX lpBuffer);
  }
}
"@ -ErrorAction Stop
    }

    $memory = New-Object MemoryStatus.NativeMethods+MEMORYSTATUSEX
    [void][MemoryStatus.NativeMethods]::GlobalMemoryStatusEx($memory)

    $usedBytes = $memory.ullTotalPhys - $memory.ullAvailPhys
    return [pscustomobject]@{
      LoadPercent = [int]$memory.dwMemoryLoad
      TotalGB = [math]::Round($memory.ullTotalPhys / 1GB, 2)
      AvailableGB = [math]::Round($memory.ullAvailPhys / 1GB, 2)
      UsedGB = [math]::Round($usedBytes / 1GB, 2)
    }
  } catch {
    return $null
  }
}

function Remove-FolderContents {
  param([Parameter(Mandatory = $true)][string]$Path)

  if (-not (Test-Path -LiteralPath $Path)) {
    return
  }

  try {
    $resolved = (Resolve-Path -LiteralPath $Path -ErrorAction Stop).Path.TrimEnd('\')
  } catch {
    return
  }

  # AI safety note: this function deletes children only, but still blocks dangerous root targets.
  $protectedRoots = @(
    $env:SystemDrive.TrimEnd('\'),
    $env:windir.TrimEnd('\'),
    $env:ProgramData.TrimEnd('\'),
    $env:ProgramFiles.TrimEnd('\'),
    ${env:ProgramFiles(x86)}.TrimEnd('\'),
    $env:USERPROFILE.TrimEnd('\')
  ) | Where-Object { -not [string]::IsNullOrWhiteSpace($_) }

  if ($protectedRoots -contains $resolved) {
    Write-Warn "Skipping protected folder root: $resolved"
    return
  }

  Get-ChildItem -LiteralPath $resolved -Force -ErrorAction SilentlyContinue | ForEach-Object {
    try {
      Remove-Item -LiteralPath $_.FullName -Recurse -Force -ErrorAction Stop
    } catch {}
  }
}

function Remove-InboxApp {
  param([Parameter(Mandatory = $true)][string]$Pattern)

  # Removes installed packages for existing users and provisioned packages for future users.
  Get-AppxPackage -Name $Pattern -AllUsers -ErrorAction SilentlyContinue | ForEach-Object {
    try {
      Remove-AppxPackage -Package $_.PackageFullName -AllUsers -ErrorAction Stop
      Write-Ok "Removed app package: $($_.Name)"
    } catch {
      try {
        Remove-AppxPackage -Package $_.PackageFullName -ErrorAction Stop
        Write-Ok "Removed current-user app package: $($_.Name)"
      } catch {}
    }
  }

  Get-AppxProvisionedPackage -Online -ErrorAction SilentlyContinue |
    Where-Object { $_.DisplayName -like $Pattern } |
    ForEach-Object {
      try {
        Remove-AppxProvisionedPackage -Online -PackageName $_.PackageName -ErrorAction Stop | Out-Null
        Write-Ok "Removed provisioned app: $($_.DisplayName)"
      } catch {}
    }
}

function Stop-ProcessesByName {
  param([Parameter(Mandatory = $true)][string[]]$Names)

  foreach ($name in $Names) {
    Get-Process -Name $name -ErrorAction SilentlyContinue |
      Where-Object { $_.Name -notmatch $VanguardProcessRegex } |
      Stop-Process -Force -ErrorAction SilentlyContinue
  }
}

function Stop-ServicesByName {
  param([Parameter(Mandatory = $true)][string[]]$Names)

  foreach ($serviceName in $Names) {
    try {
      Stop-Service -Name $serviceName -Force -ErrorAction Stop
    } catch {
      Write-Warn "Could not stop service: $serviceName"
    }
  }
}

function Apply-WindowsSettings {
  Write-Step 'Applying Windows 11 low-bloat settings'

  # Taskbar/search/widgets/chat/Copilot: removes background surfaces and visual noise.
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced' -Name 'TaskbarDa' -Value 0
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced' -Name 'TaskbarMn' -Value 0
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced' -Name 'ShowCopilotButton' -Value 0
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Search' -Name 'SearchboxTaskbarMode' -Value 0
  Set-DwordValue -Path 'HKCU:\Software\Policies\Microsoft\Windows\WindowsCopilot' -Name 'TurnOffWindowsCopilot' -Value 1

  # Visual effects: small RAM/GPU win and less shell overhead.
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize' -Name 'EnableTransparency' -Value 0
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\VisualEffects' -Name 'VisualFXSetting' -Value 2
  Set-ItemProperty -Path 'HKCU:\Control Panel\Desktop\WindowMetrics' -Name 'MinAnimate' -Value '0'

  # Consumer content and suggestions: stops many "helpful" recommendations and silent app suggestions.
  Set-DwordValue -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\CloudContent' -Name 'DisableWindowsConsumerFeatures' -Value 1
  Set-DwordValue -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\CloudContent' -Name 'DisableConsumerAccountStateContent' -Value 1
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\BackgroundAccessApplications' -Name 'GlobalUserDisabled' -Value 1

  $contentDeliveryFlags = @(
    'ContentDeliveryAllowed',
    'OemPreInstalledAppsEnabled',
    'PreInstalledAppsEnabled',
    'SilentInstalledAppsEnabled',
    'SoftLandingEnabled',
    'SubscribedContent-310093Enabled',
    'SubscribedContent-338388Enabled',
    'SubscribedContent-338389Enabled',
    'SystemPaneSuggestionsEnabled'
  )
  foreach ($flag in $contentDeliveryFlags) {
    Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager' -Name $flag -Value 0
  }

  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced' -Name 'Start_AccountNotifications' -Value 0
  Set-DwordValue -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' -Name 'EnableActivityFeed' -Value 0
  Set-DwordValue -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' -Name 'PublishUserActivities' -Value 0
  Set-DwordValue -Path 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\System' -Name 'UploadUserActivities' -Value 0

  # Storage Sense: lets Windows keep doing safe temp cleanup later.
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\StorageSense\Parameters\StoragePolicy' -Name '01' -Value 1
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\StorageSense\Parameters\StoragePolicy' -Name '04' -Value 1
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\StorageSense\Parameters\StoragePolicy' -Name '08' -Value 1
  Set-DwordValue -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\StorageSense\Parameters\StoragePolicy' -Name '32' -Value 0
}

function Remove-StartupBloat {
  Write-Step 'Removing common startup entries'

  $startupNames = @(
    'OneDrive',
    'com.squirrel.Teams.Teams',
    'Teams',
    'Microsoft Teams'
  )

  foreach ($startupName in $startupNames) {
    Remove-ItemProperty -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name $startupName -ErrorAction SilentlyContinue
  }
}

function Remove-CommonInboxApps {
  Write-Step 'Removing common Windows inbox bloat apps'

  $bloatApps = @(
    'Clipchamp.Clipchamp',
    'Microsoft.BingNews',
    'Microsoft.BingSearch',
    'Microsoft.BingWeather',
    'Microsoft.GamingApp',
    'Microsoft.GetHelp',
    'Microsoft.Getstarted',
    'Microsoft.Microsoft3DViewer',
    'Microsoft.MicrosoftOfficeHub',
    'Microsoft.MicrosoftSolitaireCollection',
    'Microsoft.MicrosoftStickyNotes',
    'Microsoft.MixedReality.Portal',
    'Microsoft.OutlookForWindows',
    'Microsoft.People',
    'Microsoft.PowerAutomateDesktop',
    'Microsoft.SkypeApp',
    'Microsoft.Todos',
    'Microsoft.Windows.DevHome',
    'Microsoft.WindowsAlarms',
    'Microsoft.WindowsCommunicationsApps',
    'Microsoft.WindowsFeedbackHub',
    'Microsoft.WindowsMaps',
    'Microsoft.Xbox.TCUI',
    'Microsoft.XboxApp',
    'Microsoft.XboxGameOverlay',
    'Microsoft.XboxGamingOverlay',
    'Microsoft.XboxIdentityProvider',
    'Microsoft.XboxSpeechToTextOverlay',
    'Microsoft.YourPhone',
    'Microsoft.ZuneMusic',
    'Microsoft.ZuneVideo',
    'MicrosoftCorporationII.MicrosoftFamily',
    'MicrosoftCorporationII.QuickAssist',
    'MSTeams'
  )

  $index = 0
  foreach ($app in $bloatApps) {
    $index++
    Write-Info "App cleanup $index/$($bloatApps.Count): $app"
    Remove-InboxApp -Pattern $app
  }
}

function Invoke-OptionalWingetCleanup {
  if (-not $RunWingetCleanup) {
    return
  }

  Write-Step 'Optional winget cleanup'
  $winget = Get-Command winget.exe -ErrorAction SilentlyContinue
  if (-not $winget) {
    Write-Warn 'winget not found; skipping'
    return
  }

  $wingetIds = @(
    'Microsoft.Teams',
    'Microsoft.DevHome',
    'Microsoft.BingNews',
    'Microsoft.BingWeather',
    'Microsoft.Clipchamp',
    'Microsoft.XboxApp',
    'Microsoft.GamingApp'
  )

  $index = 0
  foreach ($id in $wingetIds) {
    $index++
    Write-Info "winget cleanup $index/$($wingetIds.Count): $id"
    try {
      & $winget.Source uninstall --id $id --silent --accept-source-agreements --disable-interactivity | Out-Null
    } catch {}
  }
}

function Clear-JunkFiles {
  Write-Step 'Deleting temp and cache files'

  # AI note: prefetch is intentionally not cleared; Windows uses it to speed app launches.
  $tempFolders = @(
    $env:TEMP,
    $env:TMP,
    "$env:LOCALAPPDATA\Temp",
    "$env:windir\Temp",
    "$env:LOCALAPPDATA\Microsoft\Windows\INetCache",
    "$env:LOCALAPPDATA\Microsoft\Windows\Explorer",
    "$env:LOCALAPPDATA\Microsoft\Edge\User Data\Default\Cache",
    "$env:LOCALAPPDATA\Microsoft\Edge\User Data\Default\Code Cache",
    "$env:LOCALAPPDATA\BraveSoftware\Brave-Browser\User Data\Default\Cache",
    "$env:LOCALAPPDATA\BraveSoftware\Brave-Browser\User Data\Default\Code Cache",
    "$env:LOCALAPPDATA\Google\Chrome\User Data\Default\Cache",
    "$env:LOCALAPPDATA\Google\Chrome\User Data\Default\Code Cache"
  ) | Where-Object { -not [string]::IsNullOrWhiteSpace($_) } | Select-Object -Unique

  $index = 0
  foreach ($folder in $tempFolders) {
    $index++
    Write-Info "Temp cleanup $index/$($tempFolders.Count): $folder"
    Remove-FolderContents -Path $folder
  }

  Write-Info 'Clearing Windows Update and Delivery Optimization caches'
  $services = @('wuauserv', 'bits', 'dosvc')
  foreach ($service in $services) {
    try { Stop-Service -Name $service -Force -ErrorAction Stop } catch {}
  }

  Remove-FolderContents -Path "$env:windir\SoftwareDistribution\Download"
  Remove-FolderContents -Path "$env:ProgramData\Microsoft\Windows\DeliveryOptimization\Cache"

  foreach ($service in $services) {
    try { Start-Service -Name $service -ErrorAction Stop } catch {}
  }

  try {
    Clear-RecycleBin -Force -ErrorAction Stop
  } catch {}
}

function Invoke-SlowDiskMaintenance {
  if ($RunComponentCleanup) {
    Write-Step 'Optional DISM component cleanup'
    $ok = Invoke-ProcessWithHeartbeat -FilePath 'Dism.exe' -ArgumentList @('/Online', '/Cleanup-Image', '/StartComponentCleanup') -Label 'DISM component cleanup' -IntervalSeconds 15 -TimeoutSeconds 1800
    if (-not $ok) {
      Write-Warn 'Could not run DISM component cleanup'
    }
  }
}

function Open-LegacyDiskCleanup {
  Write-Step 'Launching legacy Disk Cleanup UI'

  $cleanmgr = Join-Path $env:windir 'System32\cleanmgr.exe'
  if (-not (Test-Path -LiteralPath $cleanmgr)) {
    Write-Warn 'cleanmgr.exe was not found.'
    return
  }

  Write-Info 'Disk Cleanup is a legacy opaque UI tool. It will run in a separate window.'
  Write-Info 'The script will not wait for it, so Disk Cleanup cannot freeze the cleanup run.'
  Start-Process -FilePath $cleanmgr -ArgumentList @('/d', $env:SystemDrive.TrimEnd(':')) -ErrorAction SilentlyContinue
}

function Clear-SystemRestoreData {
  Write-Step 'Restore point and shadow copy cleanup'

  Write-Warn "This deletes all restore points/shadow copies for $env:SystemDrive."
  Write-Warn 'Use this only after testing that the PC is good.'
  Write-Host 'Type DELETE to continue: ' -NoNewline -ForegroundColor Yellow
  $confirmation = (Read-Host).Trim()
  if ($confirmation -ne 'DELETE') {
    Write-Warn 'Restore cleanup cancelled.'
    return
  }

  $freeBefore = Get-SystemDriveFreeGB
  if ($null -ne $freeBefore) {
    Write-Info "System drive free space before restore cleanup: $freeBefore GB"
  }

  $ok = Invoke-ProcessWithHeartbeat -FilePath 'vssadmin.exe' -ArgumentList @('Delete', 'Shadows', "/For=$env:SystemDrive", '/All', '/Quiet') -Label 'Restore point cleanup' -IntervalSeconds 10
  if (-not $ok) {
    Write-Warn 'Restore cleanup did not complete successfully.'
  }

  $freeAfter = Get-SystemDriveFreeGB
  if (($null -ne $freeBefore) -and ($null -ne $freeAfter)) {
    $freed = [math]::Round($freeAfter - $freeBefore, 2)
    Write-Ok "System drive free space after restore cleanup: $freeAfter GB"
    Write-Info "Approximate space change: $freed GB"
  }
}

function Stop-BackgroundBloat {
  Write-Step 'Stopping restartable background processes and services'

  Stop-ProcessesByName -Names @(
    'PhoneExperienceHost',
    'CrossDeviceService',
    'CrossDeviceResume',
    'LockApp',
    'SystemSettings',
    'ShellExperienceHost',
    'SearchHost',
    'msedgewebview2',
    'MicrosoftStartFeedProvider',
    'AsusSoftwareManagerAgent',
    'RuntimeBroker',
    'brave',
    'OneDrive.Sync.Service',
    'OneDrive',
    'Teams',
    'ms-teams'
  )

  $services = @(
    'DSAService',
    'DSAUpdateService',
    'ESRV_SVC_QUEENCREEK',
    'USER_ESRV_SVC_QUEENCREEK',
    'Intel(R) SUR QC SAM',
    'SystemUsageReportSvc_QUEENCREEK',
    'IntelTelemetryAgent',
    'CDPSvc',
    'PhoneSvc',
    'WSearch',
    'XblAuthManager',
    'XblGameSave',
    'XboxGipSvc',
    'XboxNetApiSvc'
  )

  Get-Service -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -like 'CDPUserSvc_*' } |
    ForEach-Object { $services += $_.Name }

  Stop-ServicesByName -Names $services

  try { Set-Service -Name 'WSearch' -StartupType Manual -ErrorAction Stop } catch { Write-Warn 'Could not change WSearch startup type' }
  foreach ($service in @('XblAuthManager', 'XblGameSave', 'XboxGipSvc', 'XboxNetApiSvc')) {
    try { Set-Service -Name $service -StartupType Manual -ErrorAction Stop } catch {}
  }
}

function Restart-ExplorerShell {
  Write-Step 'Restarting Explorer'

  Get-Process -Name explorer -ErrorAction SilentlyContinue |
    Stop-Process -Force -ErrorAction SilentlyContinue

  Start-Sleep -Seconds 2
  Start-Process explorer.exe
  Start-Sleep -Seconds 2
}

function Trim-ProcessWorkingSets {
  Write-Step 'Trimming process working sets'

  Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class MemoryTools {
  [DllImport("kernel32.dll")]
  public static extern bool SetProcessWorkingSetSize(IntPtr proc, int min, int max);
}
"@ -ErrorAction SilentlyContinue

  Get-Process | Where-Object { $_.Name -notmatch $WorkingSetSkipRegex } | ForEach-Object {
    try {
      [void][MemoryTools]::SetProcessWorkingSetSize($_.Handle, -1, -1)
    } catch {}
  }
}

function Show-Summary {
  Write-Step 'Summary'

  Write-Host 'Top RAM users now:' -ForegroundColor White
  Get-Process |
    Sort-Object -Descending WorkingSet64 |
    Select-Object -First 20 Name,Id,@{Name='MB';Expression={[math]::Round($_.WorkingSet64 / 1MB, 1)}} |
    Format-Table -AutoSize

  Write-Host ''
  Write-Host 'Vanguard/Riot check:' -ForegroundColor White
  Get-Process |
    Where-Object { $_.Name -match 'vg|riot|vanguard' } |
    Select-Object Name,Id,@{Name='MB';Expression={[math]::Round($_.WorkingSet64 / 1MB, 1)}} |
    Format-Table -AutoSize
}

Assert-Admin

Write-Banner
try { Start-Transcript -Path $LogPath -Append | Out-Null } catch {}
Write-Info "$ScriptName started"

Select-CleanupMode
if ($CleanupMode -eq 'RestoreCleanup') {
  Clear-SystemRestoreData
  Exit-Cleanly -Message 'Restore cleanup complete.' -SubMessage 'Close this window when you are done reviewing the output.'
}

if ($DeepMode) {
  $CreateRestorePoint = Read-YesNo -Question 'Try to create a restore point first? This can fail if System Restore is disabled.' -Default $false
  if ($CreateRestorePoint) {
    $script:TotalSteps = 12
  }
}

$freeBeforeGB = Get-SystemDriveFreeGB
if ($null -ne $freeBeforeGB) {
  Write-Info "System drive free space before cleanup: $freeBeforeGB GB"
}

$memoryBefore = Get-MemorySnapshot
if ($null -ne $memoryBefore) {
  Write-Info "RAM before cleanup: $($memoryBefore.UsedGB) GB used, $($memoryBefore.AvailableGB) GB available, $($memoryBefore.LoadPercent)% load"
}

if ($CreateRestorePoint) {
  Write-Step 'Optional restore point'
  try {
    Checkpoint-Computer -Description 'Before Trim Windows RAM cleanup' -RestorePointType MODIFY_SETTINGS -ErrorAction Stop
    Write-Ok 'Restore point created'
  } catch {
    Write-Warn 'Could not create restore point'
  }
}

Apply-WindowsSettings
Remove-StartupBloat
Remove-CommonInboxApps
Invoke-OptionalWingetCleanup
Clear-JunkFiles
Invoke-SlowDiskMaintenance
Stop-BackgroundBloat
Restart-ExplorerShell
Trim-ProcessWorkingSets
Show-Summary
if ($DeepMode) {
  Open-LegacyDiskCleanup
}

$freeAfterGB = Get-SystemDriveFreeGB
$memoryAfter = Get-MemorySnapshot
if (($null -ne $freeBeforeGB) -and ($null -ne $freeAfterGB)) {
  $freedGB = [math]::Round($freeAfterGB - $freeBeforeGB, 2)
  Write-Host ''
  Write-UiLine -Color DarkGreen
  Write-Host '  Cleanup Result' -ForegroundColor Green
  Write-UiLine -Color DarkGreen
  Write-Ok "System drive free space after cleanup: $freeAfterGB GB"
  if ($freedGB -ge 0) {
    Write-Ok "Approximate space gained: $freedGB GB"
  } else {
    Write-Warn "Approximate space change: $freedGB GB"
  }
}

if (($null -ne $memoryBefore) -and ($null -ne $memoryAfter)) {
  $ramFreedGB = [math]::Round($memoryAfter.AvailableGB - $memoryBefore.AvailableGB, 2)
  Write-Host ''
  Write-UiLine -Color DarkGreen
  Write-Host '  RAM Result' -ForegroundColor Green
  Write-UiLine -Color DarkGreen
  Write-Ok "RAM after cleanup: $($memoryAfter.UsedGB) GB used, $($memoryAfter.AvailableGB) GB available, $($memoryAfter.LoadPercent)% load"
  if ($ramFreedGB -ge 0) {
    Write-Ok "Approximate RAM made available: $ramFreedGB GB"
  } else {
    Write-Warn "Approximate RAM availability change: $ramFreedGB GB"
  }
}

Exit-Cleanly
