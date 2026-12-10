// upupa_dart/test/upupa_dart_test.dart
import 'package:test/test.dart';
import 'package:upupa_dart/upupa_dart.dart';

void main() {
  group('upupa_dart barrel exports', () {
    test('exposes core client, auth store, and services', () {
      final authStore = AuthStore();
      final client = UpupaClient('http://localhost:8090', authStore: authStore);

      expect(client.baseUrl, 'http://localhost:8090');
      expect(client.authStore, same(authStore));
      expect(client.auth, isA<AuthService>());
      expect(client.records, isA<RecordService>());
      expect(client.collections, isA<CollectionService>());
      expect(client.storage, isA<StorageService>());
      expect(client.realtime, isA<RealtimeService>());

      expect(Field(name: 'title', type: 'text').name, 'title');
    });
  });
}
