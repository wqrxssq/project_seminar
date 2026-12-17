import { Link } from 'expo-router';
import { Text, View } from 'react-native';

export default function NotFound() {
  return (
    <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
      <Text>Такой страницы нет</Text>
      <Link href="/">На главную</Link>
    </View>
  );
}
