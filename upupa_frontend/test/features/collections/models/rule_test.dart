// upupa_frontend/test/features/collections/models/rule_test.dart
import 'package:flutter_test/flutter_test.dart';
import 'package:upupa_frontend/features/collections/models/rule.dart';

void main() {
  group('Rule', () {
    test('fromJson and toJson serialize all rule attributes', () {
      final json = {
        'name': 'create_rule',
        'type': 'create',
        'condition': '@request.auth.id != ""',
        'action': 'allow',
        'enabled': true,
      };

      final rule = Rule.fromJson(json);
      expect(rule.name, 'create_rule');
      expect(rule.type, 'create');
      expect(rule.condition, '@request.auth.id != ""');
      expect(rule.action, 'allow');
      expect(rule.enabled, isTrue);

      expect(rule.toJson(), json);
    });

    test('copyWith updates specified fields and preserves unchanged ones', () {
      final original = Rule(
        name: 'view_rule',
        type: 'view',
        condition: 'true',
        action: 'allow',
        enabled: true,
      );

      final updated = original.copyWith(
        condition: 'published = true',
        enabled: false,
      );

      expect(updated.name, 'view_rule');
      expect(updated.type, 'view');
      expect(updated.condition, 'published = true');
      expect(updated.action, 'allow');
      expect(updated.enabled, isFalse);

      expect(original.condition, 'true');
      expect(original.enabled, isTrue);
    });
  });
}
