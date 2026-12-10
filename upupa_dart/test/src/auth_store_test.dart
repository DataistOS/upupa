// upupa_dart/test/auth_store_test.dart
import 'package:test/test.dart';
import 'package:upupa_dart/src/auth_store.dart';

void main() {
  group('AuthStore', () {
    test('initializes with empty state and isValid == false by default', () {
      final store = AuthStore();

      expect(store.token, isNull);
      expect(store.refreshToken, isNull);
      expect(store.record, isNull);
      expect(store.isValid, isFalse);
    });

    test('initializes with provided values and checks isValid', () {
      final rec = {'id': 'u1', 'email': 'a@b.com'};
      final store = AuthStore(
        token: 'tok_123',
        refreshToken: 'ref_456',
        record: rec,
      );

      expect(store.token, 'tok_123');
      expect(store.refreshToken, 'ref_456');
      expect(store.record, rec);
      expect(store.isValid, isTrue);

      final emptyTokenStore = AuthStore(token: '');
      expect(emptyTokenStore.isValid, isFalse);
    });

    test('save updates token with optional refreshToken and record', () {
      final store = AuthStore();
      final rec = {'id': 'u2'};

      store.save('new_tok', 'new_ref', rec);

      expect(store.token, 'new_tok');
      expect(store.refreshToken, 'new_ref');
      expect(store.record, rec);
      expect(store.isValid, isTrue);
    });

    test('save resets refreshToken when second positional arg is a Map', () {
      final store = AuthStore(token: 'old_tok', refreshToken: 'old_ref');
      final rec = {'role': 'admin'};

      store.save('tok_map', rec);

      expect(store.token, 'tok_map');
      expect(store.refreshToken, isNull);
      expect(store.record, rec);
      expect(store.isValid, isTrue);
    });

    test('clear resets token, refreshToken, record, and isValid', () {
      final store = AuthStore(
        token: 'tok',
        refreshToken: 'ref',
        record: {'id': '1'},
      );

      store.clear();

      expect(store.token, isNull);
      expect(store.refreshToken, isNull);
      expect(store.record, isNull);
      expect(store.isValid, isFalse);
    });
  });
}
