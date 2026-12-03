import React from 'react';
import { ActivityIndicator, View } from 'react-native';
import { NavigationContainer, DefaultTheme } from '@react-navigation/native';
import { createNativeStackNavigator } from '@react-navigation/native-stack';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import { Ionicons } from '@expo/vector-icons';
import { useAuth } from '../auth/AuthContext';
import { colors } from '../theme';
import LoginScreen from '../screens/LoginScreen';
import StudyScreen from '../screens/StudyScreen';
import DecksScreen from '../screens/DecksScreen';
import DeckDetailScreen from '../screens/DeckDetailScreen';
import DictionaryScreen from '../screens/DictionaryScreen';
import EntryScreen from '../screens/EntryScreen';
import KanjiScreen from '../screens/KanjiScreen';
import AnalyzeScreen from '../screens/AnalyzeScreen';
import ProfileScreen from '../screens/ProfileScreen';
import LeaderboardScreen from '../screens/LeaderboardScreen';

const Stack = createNativeStackNavigator();
const Tab = createBottomTabNavigator();

const icons: Record<string, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Study: ['flash', 'flash-outline'],
  Decks: ['albums', 'albums-outline'],
  Dictionary: ['search', 'search-outline'],
  Analyze: ['text', 'text-outline'],
  Profile: ['person', 'person-outline'],
};
const titles: Record<string, string> = { Study: 'Çalış', Decks: 'Desteler', Dictionary: 'Sözlük', Analyze: 'Analiz', Profile: 'Profil' };

function Tabs() {
  return (
    <Tab.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarStyle: { height: 64, paddingTop: 7, paddingBottom: 5, backgroundColor: '#FFFFFF', borderTopColor: colors.line, borderTopWidth: 1 },
        tabBarLabelStyle: { fontSize: 11, fontWeight: '600' },
        tabBarActiveTintColor: colors.indigo,
        tabBarInactiveTintColor: colors.muted,
        tabBarLabel: titles[route.name],
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons name={icons[route.name][focused ? 0 : 1]} size={size} color={color} />
        ),
      })}
    >
      <Tab.Screen name="Study" component={StudyScreen} />
      <Tab.Screen name="Decks" component={DecksScreen} />
      <Tab.Screen name="Dictionary" component={DictionaryScreen} />
      <Tab.Screen name="Analyze" component={AnalyzeScreen} />
      <Tab.Screen name="Profile" component={ProfileScreen} />
    </Tab.Navigator>
  );
}

const theme = { ...DefaultTheme, colors: { ...DefaultTheme.colors, background: colors.paper, primary: colors.indigo } };

export default function RootNavigator() {
  const { user, ready } = useAuth();
  if (!ready) {
    return <View style={{ flex: 1, justifyContent: 'center' }}><ActivityIndicator color={colors.indigo} /></View>;
  }
  return (
    <NavigationContainer theme={theme}>
      <Stack.Navigator screenOptions={{ headerTintColor: colors.indigo, headerBackTitle: 'Geri' }}>
        {user ? (
          <>
            <Stack.Screen name="Tabs" component={Tabs} options={{ headerShown: false }} />
            <Stack.Screen name="Deck" component={DeckDetailScreen} options={({ route }: any) => ({ title: route.params.deck.name })} />
            <Stack.Screen name="Entry" component={EntryScreen} options={{ title: 'Sözlük kaydı' }} />
            <Stack.Screen name="Kanji" component={KanjiScreen} options={{ title: 'Kanji' }} />
            <Stack.Screen name="Leaderboard" component={LeaderboardScreen} options={{ title: 'Haftalık sıralama' }} />
          </>
        ) : (
          <Stack.Screen name="Login" component={LoginScreen} options={{ headerShown: false }} />
        )}
      </Stack.Navigator>
    </NavigationContainer>
  );
}
