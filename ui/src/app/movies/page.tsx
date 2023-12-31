'use client';

import { gql, useQuery, useSuspenseQuery } from '@apollo/client';

const query = gql`query {
    launchLatest {
        mission_name
    }
}`
export default function Movies() {
  const {data} = useSuspenseQuery(query);



  return <div>
    <h1>Movies</h1>
    <p>{(data as any).launchLatest.mission_name}</p>
  </div>
}