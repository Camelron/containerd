/*
   Copyright The containerd Authors.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

package opts

import (
	"context"
	"fmt"
	"testing"

	"github.com/containerd/errdefs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/containerd/containerd/v2/core/mount"
	"github.com/containerd/containerd/v2/core/snapshots"
)

type viewSnapshotter struct {
	snapshots.Snapshotter
	unpacked bool
	views    int
}

func (s *viewSnapshotter) View(_ context.Context, key, parent string, _ ...snapshots.Opt) ([]mount.Mount, error) {
	s.views++
	if !s.unpacked {
		return nil, fmt.Errorf("parent snapshot %s does not exist: %w", parent, errdefs.ErrNotFound)
	}
	return []mount.Mount{{Type: "erofs", Source: key + "/" + parent, Options: []string{"ro"}}}, nil
}

func TestNewViewUnpacksImageOnlyWhenMissing(t *testing.T) {
	for _, tc := range []struct {
		name      string
		unpacked  bool
		unpackErr error
		views     int
		unpacks   int
	}{
		{name: "unpacked", unpacked: true, views: 1},
		{name: "missing", views: 2, unpacks: 1},
		{name: "unpack fails", unpackErr: errdefs.ErrUnavailable, views: 1, unpacks: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sn := &viewSnapshotter{unpacked: tc.unpacked}
			unpacks := 0
			mounts, err := newView(context.Background(), sn, "view", "chain", func(context.Context) error {
				unpacks++
				sn.unpacked = tc.unpackErr == nil
				return tc.unpackErr
			})
			assert.Equal(t, tc.views, sn.views)
			assert.Equal(t, tc.unpacks, unpacks)
			if tc.unpackErr != nil {
				require.ErrorIs(t, err, tc.unpackErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []mount.Mount{{Type: "erofs", Source: "view/chain", Options: []string{"ro"}}}, mounts)
		})
	}
}
