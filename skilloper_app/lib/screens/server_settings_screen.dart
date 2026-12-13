import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../models/registration_mode.dart';
import '../models/server_settings.dart';
import '../services/api_service.dart';
import '../theme/app_colors.dart';
import '../utils/date_formatter.dart';
import '../utils/snackbar_helper.dart';
import '../widgets/settings_page.dart';
import '../widgets/settings_section.dart';

/// Admin-only choices that apply to every user from the next request.
class ServerSettingsScreen extends StatefulWidget {
  const ServerSettingsScreen({super.key});

  @override
  State<ServerSettingsScreen> createState() => _ServerSettingsScreenState();
}

class _NumberSetting {
  final String field;
  final String label;
  final String rangeText;
  final SettingRange range;
  final int Function(ServerSettings) read;
  final controller = TextEditingController();

  _NumberSetting({
    required this.field,
    required this.label,
    required this.rangeText,
    required this.range,
    required this.read,
  });

  int? get value => int.tryParse(controller.text);
  bool get valid => value != null && range.contains(value!);
  bool changedFrom(ServerSettings saved) => value != read(saved);
}

class _ServerSettingsScreenState extends State<ServerSettingsScreen> {
  final ApiService _apiService = ApiService();
  final _model = TextEditingController();
  final _quota = _NumberSetting(
    field: 'daily_question_quota',
    label: 'Quota (questions per user per 24 hours)',
    rangeText: '0 to 10,000. 0 lets only Admins generate',
    range: SettingRange.dailyQuestionQuota,
    read: (s) => s.dailyQuestionQuota,
  );
  final _maxQuestions = _NumberSetting(
    field: 'max_generation_questions',
    label: 'Max questions per generation',
    rangeText: '1 to 100',
    range: SettingRange.maxGenerationQuestions,
    read: (s) => s.maxGenerationQuestions,
  );
  final _maxNotes = _NumberSetting(
    field: 'max_study_notes_kb',
    label: 'Max study notes size (KB)',
    rangeText: '1 to 500 KB',
    range: SettingRange.maxStudyNotesKb,
    read: (s) => s.maxStudyNotesKb,
  );
  final _inviteExpiry = _NumberSetting(
    field: 'invite_expiry_hours',
    label: 'Invite expiry (hours)',
    rangeText: '1 to 720 hours (30 days). Existing invites keep theirs',
    range: SettingRange.inviteExpiryHours,
    read: (s) => s.inviteExpiryHours,
  );

  ServerSettings? _saved;
  RegistrationMode _mode = RegistrationMode.invite;
  bool _isLoading = true;
  bool _isSaving = false;
  String? _error;

  List<_NumberSetting> get _numbers => [
    _quota,
    _maxQuestions,
    _maxNotes,
    _inviteExpiry,
  ];

  Map<String, Object> get _changes {
    final saved = _saved;
    if (saved == null) return {};
    return {
      if (_model.text.trim() != saved.model) 'model': _model.text.trim(),
      for (final n in _numbers)
        if (n.changedFrom(saved)) n.field: n.value ?? -1,
      if (_mode != saved.registrationMode) 'registration_mode': _mode.name,
    };
  }

  bool get _valid => _numbers.every((n) => n.valid);

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _model.dispose();
    for (final n in _numbers) {
      n.controller.dispose();
    }
    super.dispose();
  }

  void _show(ServerSettings settings) {
    _saved = settings;
    _model.text = settings.model;
    for (final n in _numbers) {
      n.controller.text = '${n.read(settings)}';
    }
    _mode = settings.registrationMode;
  }

  Future<void> _load() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });
    try {
      final settings = await _apiService.getServerSettings();
      if (mounted) setState(() => _show(settings));
    } on Exception catch (e) {
      if (mounted) setState(() => _error = formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _save() async {
    setState(() => _isSaving = true);
    try {
      final settings = await _apiService.updateServerSettings(_changes);
      if (!mounted) return;
      setState(() => _show(settings));
      showSuccessSnackBar(context, 'Server settings saved and in force');
    } on Exception catch (e) {
      if (mounted) showErrorSnackBar(context, formatErrorMessage(e.toString()));
    } finally {
      if (mounted) setState(() => _isSaving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SettingsPage(
      title: 'Server settings',
      isLoading: _isLoading,
      error: _error,
      errorTitle: 'Could not load server settings',
      onRetry: _load,
      changed: _changes.isNotEmpty,
      canSave: _valid && !_isSaving,
      onSave: _save,
      children: _saved == null
          ? const []
          : [
              SettingsSection(
                title: 'Generation',
                children: [
                  ListTile(
                    leading: const Icon(
                      Icons.cloud_outlined,
                      color: AppColors.textSecondary,
                    ),
                    title: const Text('Provider'),
                    subtitle: const Text(
                      'Set by the server operator',
                      style: TextStyle(fontSize: 12),
                    ),
                    trailing: Text(
                      _saved!.provider,
                      style: const TextStyle(
                        color: AppColors.textPrimary,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ),
                  if (!_saved!.generationAvailable)
                    const ListTile(
                      leading: Icon(
                        Icons.info_outline,
                        color: AppColors.textSecondary,
                      ),
                      title: Text('Generation is off'),
                      subtitle: Text(
                        'No Provider API key is set on the server. The operator turns generation on by setting GENERATION_API_KEY.',
                        style: TextStyle(fontSize: 12),
                      ),
                    ),
                  _field(
                    TextField(
                      controller: _model,
                      enabled: _saved!.generationAvailable,
                      onChanged: (_) => setState(() {}),
                      decoration: InputDecoration(
                        labelText: 'Model',
                        helperText: _saved!.generationAvailable
                            ? 'Any ${_saved!.provider} model your key can use; checked with ${_saved!.provider} when you save'
                            : 'Can be changed once an API key is set',
                        border: const OutlineInputBorder(),
                      ),
                    ),
                  ),
                  _numberField(_quota),
                  _numberField(_maxQuestions),
                  _numberField(_maxNotes),
                ],
              ),
              SettingsSection(
                title: 'Sign-up',
                children: [
                  _field(
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const Text(
                          'Registration mode',
                          style: TextStyle(fontWeight: FontWeight.w500),
                        ),
                        const SizedBox(height: AppSpacing.sm),
                        SegmentedButton<RegistrationMode>(
                          segments: const [
                            ButtonSegment(
                              value: RegistrationMode.invite,
                              label: Text('Invite'),
                            ),
                            ButtonSegment(
                              value: RegistrationMode.open,
                              label: Text('Open'),
                            ),
                            ButtonSegment(
                              value: RegistrationMode.closed,
                              label: Text('Closed'),
                            ),
                          ],
                          selected: {_mode},
                          onSelectionChanged: (selected) =>
                              setState(() => _mode = selected.first),
                        ),
                        const SizedBox(height: AppSpacing.sm),
                        Text(
                          switch (_mode) {
                            RegistrationMode.invite =>
                              'Sign-up needs an invite',
                            RegistrationMode.open => 'Anyone can sign up',
                            RegistrationMode.closed => 'No one can sign up',
                          },
                          style: const TextStyle(
                            color: AppColors.textSecondary,
                            fontSize: 12,
                          ),
                        ),
                      ],
                    ),
                  ),
                  _numberField(_inviteExpiry),
                ],
              ),
            ],
    );
  }

  Widget _field(Widget child) =>
      Padding(padding: const EdgeInsets.all(AppSpacing.lg), child: child);

  Widget _numberField(_NumberSetting setting) {
    return _field(
      TextField(
        controller: setting.controller,
        keyboardType: TextInputType.number,
        inputFormatters: [FilteringTextInputFormatter.digitsOnly],
        onChanged: (_) => setState(() {}),
        decoration: InputDecoration(
          labelText: setting.label,
          helperText: setting.rangeText,
          errorText: setting.valid ? null : setting.rangeText,
          border: const OutlineInputBorder(),
        ),
      ),
    );
  }
}
