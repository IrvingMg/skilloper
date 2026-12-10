/// The tier a user is on; Premium unlocks features that cost money to run.
enum Plan {
  free('free', 'Free'),
  premium('premium', 'Premium');

  const Plan(this.value, this.label);

  final String value;
  final String label;

  /// Missing or unknown values read as Free, so nothing paid is unlocked by mistake.
  static Plan fromJson(Object? value) =>
      value == premium.value ? premium : free;
}
