import { createTheme, NavLink } from "@mantine/core";

const theme = createTheme({
	defaultRadius: "md",
	components: {
		NavLink: NavLink.extend({
			styles: {
				root: {
					borderRadius: "var(--mantine-radius-md)",
				},
			},
		}),
	},
});

export default theme;
